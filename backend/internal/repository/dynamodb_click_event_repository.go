package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"go.uber.org/zap"
)

// DynamoClickEventRepository implements ClickEventRepository using DynamoDB.
type DynamoClickEventRepository struct {
	client        *dynamodb.Client
	tableName     string
	dateIndexName string
	logger        *zap.Logger
}

func NewDynamoClickEventRepository(client *dynamodb.Client, tableName, dateIndexName string, logger *zap.Logger) *DynamoClickEventRepository {
	return &DynamoClickEventRepository{
		client:        client,
		tableName:     tableName,
		dateIndexName: dateIndexName,
		logger:        logger,
	}
}

func (r *DynamoClickEventRepository) CreateClickEvent(ctx context.Context, event *models.ClickEvent) error {
	av, err := attributevalue.MarshalMap(event)
	if err != nil {
		return fmt.Errorf("marshal click event: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &r.tableName,
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("put click event: %w", err)
	}
	return nil
}

func (r *DynamoClickEventRepository) ListClickEvents(ctx context.Context, shortCode string, fromMillis, toMillis int64, limit int32) ([]models.ClickEvent, error) {
	if fromMillis <= 0 {
		fromMillis = 0
	}
	if toMillis <= 0 {
		toMillis = time.Now().UTC().UnixMilli()
	}
	if limit <= 0 {
		limit = 10000
	}

	startKey := fmt.Sprintf("%013d", fromMillis)
	endKey := fmt.Sprintf("%013d~", toMillis)

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName: &r.tableName,
		KeyConditionExpression: stringPtr(
			"shortCode = :shortCode AND eventKey BETWEEN :startKey AND :endKey",
		),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":shortCode": &types.AttributeValueMemberS{Value: shortCode},
			":startKey":  &types.AttributeValueMemberS{Value: startKey},
			":endKey":    &types.AttributeValueMemberS{Value: endKey},
		},
		ScanIndexForward: boolPtr(true),
		Limit:            &limit,
	})
	if err != nil {
		return nil, fmt.Errorf("query click events: %w", err)
	}

	events := make([]models.ClickEvent, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &events); err != nil {
		return nil, fmt.Errorf("unmarshal click events: %w", err)
	}

	return events, nil
}
