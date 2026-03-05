package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"go.uber.org/zap"
)

// ExportQueue is an async queue abstraction for analytics exports.
type ExportQueue interface {
	Enqueue(exportID string) error
	Dequeue(ctx context.Context) (string, error)
}

type inMemoryExportQueue struct {
	ch chan string
}

func newInMemoryExportQueue(buffer int) *inMemoryExportQueue {
	if buffer <= 0 {
		buffer = 100
	}
	return &inMemoryExportQueue{ch: make(chan string, buffer)}
}

func (q *inMemoryExportQueue) Enqueue(exportID string) error {
	select {
	case q.ch <- exportID:
		return nil
	default:
		return fmt.Errorf("export queue is full")
	}
}

func (q *inMemoryExportQueue) Dequeue(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case item := <-q.ch:
		return item, nil
	}
}

// ExportService creates CSV analytics exports and delivers webhook notifications.
type ExportService struct {
	repo           repository.ExportRepository
	analytics      *AnalyticsService
	s3Client       *s3.Client
	bucket         string
	scheduleEvery  time.Duration
	webhookClient  *http.Client
	defaultWebhook string
	queue          ExportQueue
	logger         *zap.Logger
	now            func() time.Time
}

func NewExportService(repo repository.ExportRepository, analytics *AnalyticsService, s3Client *s3.Client, bucket string, scheduleEvery, webhookTimeout time.Duration, defaultWebhook string, logger *zap.Logger) *ExportService {
	if webhookTimeout <= 0 {
		webhookTimeout = 5 * time.Second
	}
	return &ExportService{
		repo:           repo,
		analytics:      analytics,
		s3Client:       s3Client,
		bucket:         strings.TrimSpace(bucket),
		scheduleEvery:  scheduleEvery,
		webhookClient:  &http.Client{Timeout: webhookTimeout},
		defaultWebhook: strings.TrimSpace(defaultWebhook),
		queue:          newInMemoryExportQueue(256),
		logger:         logger,
		now:            time.Now,
	}
}

func (s *ExportService) Start(ctx context.Context) {
	go func() {
		for {
			exportID, err := s.queue.Dequeue(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				s.logger.Warn("export queue dequeue failed", zap.Error(err))
				continue
			}
			if err := s.processJob(ctx, exportID); err != nil {
				s.logger.Warn("process export job failed", zap.Error(err), zap.String("exportId", exportID))
			}
		}
	}()

	if s.scheduleEvery > 0 {
		go s.runScheduler(ctx)
	}
}

func (s *ExportService) RequestExport(ctx context.Context, principal *models.Principal, req models.CreateAnalyticsExportRequest) (*models.AnalyticsExportJob, error) {
	requestedAt := s.now().UTC().Unix()
	exportID := uuid.NewString()
	isScheduled := req.ScheduleEvery != nil && *req.ScheduleEvery > 0
	status := "queued"
	if isScheduled {
		status = "scheduled"
	}

	job := &models.AnalyticsExportJob{
		ExportID:      exportID,
		WorkspaceID:   principal.WorkspaceID,
		OrgID:         principal.OrgID,
		ShortCode:     req.ShortCode,
		Format:        req.Format,
		Status:        status,
		IsScheduled:   isScheduled,
		ScheduleEvery: req.ScheduleEvery,
		RequestedAt:   requestedAt,
		RequestedBy:   principal.UserID,
		FromUnix:      req.From,
		ToUnix:        req.To,
		WebhookURL:    req.WebhookURL,
	}
	if isScheduled {
		nextRunAt := requestedAt + s.resolveScheduleSeconds(job)
		job.NextRunAt = &nextRunAt
	}

	if err := s.repo.CreateExportJob(ctx, job); err != nil {
		return nil, err
	}

	if isScheduled {
		return job, nil
	}

	if err := s.queue.Enqueue(exportID); err != nil {
		failureReason := err.Error()
		job.Status = "failed"
		job.FailureReason = &failureReason
		_ = s.repo.UpdateExportJob(ctx, job)
		return nil, err
	}
	return job, nil
}

func (s *ExportService) ListWorkspaceExports(ctx context.Context, workspaceID string, limit int32) ([]models.AnalyticsExportJob, error) {
	return s.repo.ListExportsByWorkspace(ctx, workspaceID, limit)
}

func (s *ExportService) processJob(ctx context.Context, exportID string) error {
	job, err := s.repo.GetExportJob(ctx, exportID)
	if err != nil {
		return err
	}

	job.Status = "processing"
	job.FailureReason = nil
	if err := s.repo.UpdateExportJob(ctx, job); err != nil {
		return err
	}

	analytics, err := s.analytics.GetAnalytics(ctx, job.ShortCode, time.Unix(job.FromUnix, 0).UTC(), time.Unix(job.ToUnix, 0).UTC(), "hour")
	if err != nil {
		return s.markFailed(ctx, job, fmt.Sprintf("analytics load failed: %v", err))
	}

	csvPayload, err := buildAnalyticsCSV(analytics)
	if err != nil {
		return s.markFailed(ctx, job, fmt.Sprintf("csv build failed: %v", err))
	}

	if s.s3Client != nil && s.bucket != "" {
		key := fmt.Sprintf("exports/%s/%s-%d.csv", job.WorkspaceID, job.ShortCode, s.now().UTC().Unix())
		_, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      &s.bucket,
			Key:         &key,
			Body:        bytes.NewReader(csvPayload),
			ContentType: stringPtr("text/csv"),
		})
		if err != nil {
			return s.markFailed(ctx, job, fmt.Sprintf("s3 put failed: %v", err))
		}
		job.S3Bucket = &s.bucket
		job.S3Key = &key
	}

	nowUnix := s.now().UTC().Unix()
	job.CompletedAt = &nowUnix
	if job.IsScheduled {
		job.Status = "scheduled"
		job.LastRunAt = &nowUnix
		nextRunAt := nowUnix + s.resolveScheduleSeconds(job)
		job.NextRunAt = &nextRunAt
		job.FailureReason = nil
	} else {
		job.Status = "completed"
	}
	if err := s.repo.UpdateExportJob(ctx, job); err != nil {
		return err
	}

	if err := s.notifyWebhook(ctx, job); err != nil {
		s.logger.Warn("export webhook failed", zap.Error(err), zap.String("exportId", job.ExportID))
	}
	return nil
}

func (s *ExportService) markFailed(ctx context.Context, job *models.AnalyticsExportJob, reason string) error {
	nowUnix := s.now().UTC().Unix()
	job.CompletedAt = &nowUnix
	if job.IsScheduled {
		job.Status = "scheduled"
		job.LastRunAt = &nowUnix
		nextRunAt := nowUnix + s.resolveScheduleSeconds(job)
		job.NextRunAt = &nextRunAt
	} else {
		job.Status = "failed"
	}
	job.FailureReason = &reason
	return s.repo.UpdateExportJob(ctx, job)
}

func (s *ExportService) runScheduler(ctx context.Context) {
	pollEvery := 30 * time.Second
	if s.scheduleEvery > 0 && s.scheduleEvery < pollEvery {
		pollEvery = s.scheduleEvery
	}
	if pollEvery <= 0 {
		pollEvery = 30 * time.Second
	}

	ticker := time.NewTicker(pollEvery)
	defer ticker.Stop()

	for {
		if err := s.enqueueDueScheduled(ctx); err != nil {
			s.logger.Warn("scheduled export enqueue failed", zap.Error(err))
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *ExportService) enqueueDueScheduled(ctx context.Context) error {
	nowUnix := s.now().UTC().Unix()
	dueItems, err := s.repo.ListScheduledDue(ctx, nowUnix, 200)
	if err != nil {
		return err
	}

	for _, item := range dueItems {
		job := item
		if !job.IsScheduled {
			continue
		}
		interval := s.resolveScheduleSeconds(&job)
		nextRun := nowUnix + interval
		job.NextRunAt = &nextRun
		job.Status = "queued"
		if err := s.repo.UpdateExportJob(ctx, &job); err != nil {
			s.logger.Warn("failed to update scheduled export before queueing", zap.Error(err), zap.String("exportId", job.ExportID))
			continue
		}
		if err := s.queue.Enqueue(job.ExportID); err != nil {
			retryAt := nowUnix + int64((30 * time.Second).Seconds())
			job.Status = "scheduled"
			job.NextRunAt = &retryAt
			reason := fmt.Sprintf("queue enqueue failed: %v", err)
			job.FailureReason = &reason
			_ = s.repo.UpdateExportJob(ctx, &job)
			s.logger.Warn("failed to enqueue scheduled export", zap.Error(err), zap.String("exportId", job.ExportID))
		}
	}
	return nil
}

func (s *ExportService) resolveScheduleSeconds(job *models.AnalyticsExportJob) int64 {
	if job != nil && job.ScheduleEvery != nil && *job.ScheduleEvery > 0 {
		return *job.ScheduleEvery
	}
	if s.scheduleEvery > 0 {
		return int64(s.scheduleEvery.Seconds())
	}
	return int64((12 * time.Hour).Seconds())
}

func (s *ExportService) notifyWebhook(ctx context.Context, job *models.AnalyticsExportJob) error {
	webhookURL := s.defaultWebhook
	if job.WebhookURL != nil && strings.TrimSpace(*job.WebhookURL) != "" {
		webhookURL = strings.TrimSpace(*job.WebhookURL)
	}
	if webhookURL == "" {
		return nil
	}
	validatedWebhookURL, err := sanitizeOutboundURL(webhookURL, false)
	if err != nil {
		return fmt.Errorf("invalid webhook url: %w", err)
	}

	payload := map[string]interface{}{
		"event":     "analytics.export.completed",
		"exportId":  job.ExportID,
		"workspace": job.WorkspaceID,
		"shortCode": job.ShortCode,
		"status":    job.Status,
		"bucket":    job.S3Bucket,
		"key":       job.S3Key,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, validatedWebhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	// #nosec G704 -- webhook URL is sanitized with sanitizeOutboundURL before request creation.
	resp, err := s.webhookClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("webhook status %d", resp.StatusCode)
	}
	return nil
}

func buildAnalyticsCSV(analytics *models.URLAnalyticsResponse) ([]byte, error) {
	buffer := bytes.NewBuffer(nil)
	writer := csv.NewWriter(buffer)

	if err := writer.Write([]string{"bucket", "total_clicks", "unique_clicks"}); err != nil {
		return nil, err
	}
	for _, point := range analytics.TimeSeries {
		if err := writer.Write([]string{point.Bucket, fmt.Sprintf("%d", point.Total), fmt.Sprintf("%d", point.Unique)}); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func stringPtr(value string) *string {
	return &value
}
