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
	"go.uber.org/zap"
)

// DynamoAPIKeyRepository implements APIKeyRepository.
type DynamoAPIKeyRepository struct {
	client             *dynamodb.Client
	tableName          string
	workspaceIndexName string
	logger             *zap.Logger
	metrics            *appmetrics.Metrics
}

func NewDynamoAPIKeyRepository(client *dynamodb.Client, tableName, workspaceIndexName string, logger *zap.Logger, metrics *appmetrics.Metrics) *DynamoAPIKeyRepository {
	return &DynamoAPIKeyRepository{
		client:             client,
		tableName:          tableName,
		workspaceIndexName: workspaceIndexName,
		logger:             logger,
		metrics:            metrics,
	}
}

func (r *DynamoAPIKeyRepository) CreateAPIKey(ctx context.Context, item *models.APIKey) error {
	start := time.Now()
	defer r.observe("create_api_key", start)

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal api key: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           &r.tableName,
		Item:                av,
		ConditionExpression: stringPtr("attribute_not_exists(apiKeyId)"),
	})
	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrConflict
		}
		return fmt.Errorf("put api key: %w", err)
	}

	return nil
}

func (r *DynamoAPIKeyRepository) GetAPIKeyByID(ctx context.Context, apiKeyID string) (*models.APIKey, error) {
	start := time.Now()
	defer r.observe("get_api_key", start)

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"apiKeyId": &types.AttributeValueMemberS{Value: apiKeyID},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get api key: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var item models.APIKey
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal api key: %w", err)
	}

	return &item, nil
}

func (r *DynamoAPIKeyRepository) ListAPIKeysByWorkspace(ctx context.Context, workspaceID string, limit int32) ([]models.APIKey, error) {
	start := time.Now()
	defer r.observe("list_api_keys_workspace", start)

	if limit <= 0 || limit > 500 {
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
		return nil, fmt.Errorf("query api keys by workspace: %w", err)
	}

	items := make([]models.APIKey, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal api key list: %w", err)
	}
	return items, nil
}

func (r *DynamoAPIKeyRepository) UpdateAPIKey(ctx context.Context, item *models.APIKey) error {
	start := time.Now()
	defer r.observe("update_api_key", start)

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal api key update: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &r.tableName,
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("put api key update: %w", err)
	}
	return nil
}

func (r *DynamoAPIKeyRepository) DeactivateAPIKey(ctx context.Context, apiKeyID string) error {
	start := time.Now()
	defer r.observe("deactivate_api_key", start)

	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"apiKeyId": &types.AttributeValueMemberS{Value: apiKeyID},
		},
		UpdateExpression: stringPtr("SET isActive = :inactive"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":inactive": &types.AttributeValueMemberBOOL{Value: false},
		},
	})
	if err != nil {
		return fmt.Errorf("deactivate api key: %w", err)
	}
	return nil
}

func (r *DynamoAPIKeyRepository) observe(operation string, start time.Time) {
	if r.metrics == nil {
		return
	}
	r.metrics.ObserveDynamoDB(operation, time.Since(start))
}
