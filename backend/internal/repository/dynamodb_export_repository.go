package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	appmetrics "github.com/rashad-admin/url-shortner/backend/internal/metrics"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// DynamoExportRepository implements ExportRepository.
type DynamoExportRepository struct {
	client             *dynamodb.Client
	tableName          string
	workspaceIndexName string
	metrics            *appmetrics.Metrics
}

func NewDynamoExportRepository(client *dynamodb.Client, tableName, workspaceIndexName string, metrics *appmetrics.Metrics) *DynamoExportRepository {
	return &DynamoExportRepository{
		client:             client,
		tableName:          tableName,
		workspaceIndexName: workspaceIndexName,
		metrics:            metrics,
	}
}

func (r *DynamoExportRepository) CreateExportJob(ctx context.Context, job *models.AnalyticsExportJob) error {
	start := time.Now()
	defer r.observe("create_export_job", start)

	av, err := attributevalue.MarshalMap(job)
	if err != nil {
		return fmt.Errorf("marshal export job: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           &r.tableName,
		Item:                av,
		ConditionExpression: stringPtr("attribute_not_exists(exportId)"),
	})
	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrConflict
		}
		return fmt.Errorf("put export job: %w", err)
	}
	return nil
}

func (r *DynamoExportRepository) GetExportJob(ctx context.Context, exportID string) (*models.AnalyticsExportJob, error) {
	start := time.Now()
	defer r.observe("get_export_job", start)

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"exportId": &types.AttributeValueMemberS{Value: exportID},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get export job: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var item models.AnalyticsExportJob
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal export job: %w", err)
	}
	return &item, nil
}

func (r *DynamoExportRepository) UpdateExportJob(ctx context.Context, job *models.AnalyticsExportJob) error {
	start := time.Now()
	defer r.observe("update_export_job", start)

	av, err := attributevalue.MarshalMap(job)
	if err != nil {
		return fmt.Errorf("marshal export update: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &r.tableName,
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("put export update: %w", err)
	}
	return nil
}

func (r *DynamoExportRepository) ListExportsByWorkspace(ctx context.Context, workspaceID string, limit int32) ([]models.AnalyticsExportJob, error) {
	start := time.Now()
	defer r.observe("list_export_jobs", start)

	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              &r.tableName,
		IndexName:              &r.workspaceIndexName,
		KeyConditionExpression: stringPtr("workspaceId = :workspaceId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":workspaceId": &types.AttributeValueMemberS{Value: workspaceID},
		},
		Limit: &limit,
	})
	if err != nil {
		return nil, fmt.Errorf("query export jobs: %w", err)
	}

	items := make([]models.AnalyticsExportJob, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal export jobs: %w", err)
	}
	return items, nil
}

func (r *DynamoExportRepository) ListScheduledDue(ctx context.Context, dueUnix int64, limit int32) ([]models.AnalyticsExportJob, error) {
	start := time.Now()
	defer r.observe("scan_scheduled_exports_due", start)

	if limit <= 0 || limit > 1000 {
		limit = 100
	}

	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        &r.tableName,
		FilterExpression: stringPtr("isScheduled = :scheduled AND attribute_exists(nextRunAt) AND nextRunAt <= :due"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":scheduled": &types.AttributeValueMemberBOOL{Value: true},
			":due":       &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", dueUnix)},
		},
		Limit: &limit,
	})
	if err != nil {
		return nil, fmt.Errorf("scan scheduled export jobs: %w", err)
	}

	items := make([]models.AnalyticsExportJob, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal scheduled export jobs: %w", err)
	}
	return items, nil
}

func (r *DynamoExportRepository) observe(operation string, start time.Time) {
	if r.metrics == nil {
		return
	}
	r.metrics.ObserveDynamoDB(operation, time.Since(start))
}
