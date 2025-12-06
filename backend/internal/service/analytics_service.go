package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"go.uber.org/zap"
)

// ClickBuffer stores click deltas in Redis for write-behind persistence.
type ClickBuffer interface {
	IncrementClickBuffer(ctx context.Context, shortCode string) error
	FlushClickBuffers(ctx context.Context, handler func(shortCode string, delta int64) error) error
}

// AnalyticsService handles click tracking and reporting.
type AnalyticsService struct {
	clickRepo  repository.ClickEventRepository
	urlRepo    repository.URLRepository
	buffer     ClickBuffer
	geoIP      *GeoIPService
	logger     *zap.Logger
	now        func() time.Time
	ttlDays    int
	topN       int
	maxResults int32
}

func NewAnalyticsService(
	clickRepo repository.ClickEventRepository,
	urlRepo repository.URLRepository,
	buffer ClickBuffer,
	geoIP *GeoIPService,
	ttlDays int,
	logger *zap.Logger,
) *AnalyticsService {
	if ttlDays <= 0 {
		ttlDays = 90
	}

	return &AnalyticsService{
		clickRepo:  clickRepo,
		urlRepo:    urlRepo,
		buffer:     buffer,
		geoIP:      geoIP,
		logger:     logger,
		now:        time.Now,
		ttlDays:    ttlDays,
		topN:       10,
		maxResults: 50000,
	}
}

func (s *AnalyticsService) TrackClick(ctx context.Context, shortCode, ip, userAgent, referer string) error {
	now := s.now().UTC()
	timestamp := now.UnixMilli()
	ttl := now.AddDate(0, 0, s.ttlDays).Unix()

	if strings.TrimSpace(referer) == "" {
		referer = "direct"
	}

	country := "Unknown"
	if s.geoIP != nil {
		country = s.geoIP.LookupCountry(ctx, ip)
	}

	event := &models.ClickEvent{
		ShortCode: shortCode,
		EventKey:  buildClickEventKey(timestamp),
		Timestamp: timestamp,
		Date:      now.Format("2006-01-02"),
		IP:        ip,
		Country:   country,
		UserAgent: userAgent,
		Referer:   referer,
		ExpiresAt: ttl,
	}
	if err := s.clickRepo.CreateClickEvent(ctx, event); err != nil {
		return fmt.Errorf("create click event: %w", err)
	}

	if s.buffer != nil {
		if err := s.buffer.IncrementClickBuffer(ctx, shortCode); err != nil {
			s.logger.Warn("failed to increment click buffer", zap.Error(err), zap.String("shortCode", shortCode))
		}
	}

	return nil
}

func (s *AnalyticsService) FlushBufferedCounters(ctx context.Context) error {
	if s.buffer == nil {
		return nil
	}

	return s.buffer.FlushClickBuffers(ctx, func(shortCode string, delta int64) error {
		return s.urlRepo.IncrementClickCount(ctx, shortCode, delta)
	})
}

func (s *AnalyticsService) GetAnalytics(ctx context.Context, shortCode string, from, to time.Time, granularity string) (*models.URLAnalyticsResponse, error) {
	if from.IsZero() {
		from = s.now().UTC().Add(-24 * time.Hour)
	}
	if to.IsZero() {
		to = s.now().UTC()
	}
	if to.Before(from) {
		to = from.Add(time.Hour)
	}

	normalizedGranularity := normalizeGranularity(granularity)
	events, err := s.clickRepo.ListClickEvents(ctx, shortCode, from.UnixMilli(), to.UnixMilli(), s.maxResults)
	if err != nil {
		return nil, fmt.Errorf("list click events: %w", err)
	}

	countryCounts := map[string]int64{}
	referrerCounts := map[string]int64{}
	totalByBucket := map[string]int64{}
	uniqueByBucket := map[string]map[string]struct{}{}
	uniqueGlobal := map[string]struct{}{}

	for _, event := range events {
		country := event.Country
		if strings.TrimSpace(country) == "" {
			country = "Unknown"
		}
		countryCounts[country]++

		referrer := event.Referer
		if strings.TrimSpace(referrer) == "" {
			referrer = "direct"
		}
		referrerCounts[referrer]++

		if event.IP != "" {
			uniqueGlobal[event.IP] = struct{}{}
		}

		bucket := bucketKey(time.UnixMilli(event.Timestamp).UTC(), normalizedGranularity)
		totalByBucket[bucket]++
		if _, ok := uniqueByBucket[bucket]; !ok {
			uniqueByBucket[bucket] = map[string]struct{}{}
		}
		if event.IP != "" {
			uniqueByBucket[bucket][event.IP] = struct{}{}
		}
	}

	bucketKeys := make([]string, 0, len(totalByBucket))
	for bucket := range totalByBucket {
		bucketKeys = append(bucketKeys, bucket)
	}
	sort.Strings(bucketKeys)

	timeSeries := make([]models.TimeSeriesPoint, 0, len(bucketKeys))
	for _, bucket := range bucketKeys {
		uniqueCount := int64(len(uniqueByBucket[bucket]))
		timeSeries = append(timeSeries, models.TimeSeriesPoint{
			Bucket: bucket,
			Total:  totalByBucket[bucket],
			Unique: uniqueCount,
		})
	}

	response := &models.URLAnalyticsResponse{
		ShortCode:    shortCode,
		From:         from.Unix(),
		To:           to.Unix(),
		Granularity:  normalizedGranularity,
		TotalClicks:  int64(len(events)),
		UniqueClicks: int64(len(uniqueGlobal)),
		TimeSeries:   timeSeries,
		TopCountries: toTopMetrics(countryCounts, s.topN),
		TopReferrers: toTopMetrics(referrerCounts, s.topN),
	}

	return response, nil
}

func normalizeGranularity(granularity string) string {
	switch strings.ToLower(strings.TrimSpace(granularity)) {
	case "minute", "hour", "day":
		return strings.ToLower(strings.TrimSpace(granularity))
	default:
		return "hour"
	}
}

func bucketKey(t time.Time, granularity string) string {
	switch granularity {
	case "minute":
		return t.Format("2006-01-02T15:04")
	case "day":
		return t.Format("2006-01-02")
	default:
		return t.Format("2006-01-02T15:00")
	}
}

func toTopMetrics(values map[string]int64, topN int) []models.MetricCount {
	metrics := make([]models.MetricCount, 0, len(values))
	for name, count := range values {
		metrics = append(metrics, models.MetricCount{Name: name, Count: count})
	}

	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].Count == metrics[j].Count {
			return metrics[i].Name < metrics[j].Name
		}
		return metrics[i].Count > metrics[j].Count
	})

	if len(metrics) > topN {
		metrics = metrics[:topN]
	}

	return metrics
}

func buildClickEventKey(timestampMillis int64) string {
	return fmt.Sprintf("%013d#%s", timestampMillis, uuid.NewString())
}
