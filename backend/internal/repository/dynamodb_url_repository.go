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

// DynamoURLRepository implements URLRepository using DynamoDB.
type DynamoURLRepository struct {
	client        *dynamodb.Client
	tableName     string
	userIndexName string
	lookupIndex   string
	metrics       *appmetrics.Metrics
	logger        *zap.Logger
}

func NewDynamoURLRepository(client *dynamodb.Client, tableName, userIndexName, lookupIndex string, logger *zap.Logger, metrics *appmetrics.Metrics) *DynamoURLRepository {
	return &DynamoURLRepository{
		client:        client,
		tableName:     tableName,
		userIndexName: userIndexName,
		lookupIndex:   lookupIndex,
		metrics:       metrics,
		logger:        logger,
	}
}

func (r *DynamoURLRepository) CreateURL(ctx context.Context, item *models.URL) error {
	start := time.Now()
	defer r.observeDuration("create_url", start)

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal url item: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           &r.tableName,
		Item:                av,
		ConditionExpression: stringPtr("attribute_not_exists(shortCode)"),
	})
	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrConflict
		}
		return fmt.Errorf("put url item: %w", err)
	}

	return nil
}

func (r *DynamoURLRepository) GetURL(ctx context.Context, shortCode string) (*models.URL, error) {
	start := time.Now()
	defer r.observeDuration("get_url", start)

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"shortCode": &types.AttributeValueMemberS{Value: shortCode},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get url item: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var item models.URL
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal url item: %w", err)
	}

	return &item, nil
}

func (r *DynamoURLRepository) GetURLByLookupKey(ctx context.Context, lookupKey string) (*models.URL, error) {
	start := time.Now()
	defer r.observeDuration("get_url_lookup", start)

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              &r.tableName,
		IndexName:              &r.lookupIndex,
		KeyConditionExpression: stringPtr("lookupKey = :lookupKey"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":lookupKey": &types.AttributeValueMemberS{Value: lookupKey},
		},
		Limit: int32Ptr(1),
	})
	if err != nil {
		return nil, fmt.Errorf("query url by lookup key: %w", err)
	}
	if len(result.Items) == 0 {
		return nil, ErrNotFound
	}

	var items []models.URL
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal lookup items: %w", err)
	}
	if len(items) == 0 {
		return nil, ErrNotFound
	}
	return &items[0], nil
}

func (r *DynamoURLRepository) ListURLsByUser(ctx context.Context, userID string, limit int32, lastKey string) ([]models.URL, string, error) {
	start := time.Now()
	defer r.observeDuration("list_urls_by_user", start)

	queryInput := &dynamodb.QueryInput{
		TableName:              &r.tableName,
		IndexName:              &r.userIndexName,
		KeyConditionExpression: stringPtr("userId = :userId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userId": &types.AttributeValueMemberS{Value: userID},
		},
		ScanIndexForward: boolPtr(false),
		Limit:            &limit,
	}

	if lastKey != "" {
		queryInput.ExclusiveStartKey = map[string]types.AttributeValue{
			"shortCode": &types.AttributeValueMemberS{Value: lastKey},
		}
	}

	result, err := r.client.Query(ctx, queryInput)
	if err != nil {
		return nil, "", fmt.Errorf("query urls by user: %w", err)
	}

	urls := make([]models.URL, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &urls); err != nil {
		return nil, "", fmt.Errorf("unmarshal urls list: %w", err)
	}

	nextKey := ""
	if result.LastEvaluatedKey != nil {
		if keyVal, ok := result.LastEvaluatedKey["shortCode"]; ok {
			if keyMember, ok := keyVal.(*types.AttributeValueMemberS); ok {
				nextKey = keyMember.Value
			}
		}
	}

	return urls, nextKey, nil
}

func (r *DynamoURLRepository) IncrementClickCount(ctx context.Context, shortCode string, delta int64) error {
	start := time.Now()
	defer r.observeDuration("increment_click_count", start)

	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"shortCode": &types.AttributeValueMemberS{Value: shortCode},
		},
		UpdateExpression: stringPtr("SET clickCount = if_not_exists(clickCount, :zero) + :inc"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":inc":  &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", delta)},
			":zero": &types.AttributeValueMemberN{Value: "0"},
		},
	})
	if err != nil {
		return fmt.Errorf("increment click count: %w", err)
	}

	return nil
}

func (r *DynamoURLRepository) UpdateURL(ctx context.Context, item *models.URL) error {
	start := time.Now()
	defer r.observeDuration("update_url", start)

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal url update: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &r.tableName,
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("put url update: %w", err)
	}
	return nil
}

func (r *DynamoURLRepository) MarkURLConsumed(ctx context.Context, shortCode string, consumedAt int64) error {
	start := time.Now()
	defer r.observeDuration("mark_url_consumed", start)

	_, err := r.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"shortCode": &types.AttributeValueMemberS{Value: shortCode},
		},
		UpdateExpression:    stringPtr("SET consumedAt = :consumedAt"),
		ConditionExpression: stringPtr("attribute_not_exists(consumedAt)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":consumedAt": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", consumedAt)},
		},
	})
	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrConflict
		}
		return fmt.Errorf("mark url consumed: %w", err)
	}
	return nil
}

func (r *DynamoURLRepository) observeDuration(operation string, start time.Time) {
	if r.metrics == nil {
		return
	}
	r.metrics.ObserveDynamoDB(operation, time.Since(start))
}

func stringPtr(v string) *string {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

func int32Ptr(v int32) *int32 {
	return &v
}
