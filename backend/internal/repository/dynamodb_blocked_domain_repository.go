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

// DynamoBlockedDomainRepository implements BlockedDomainRepository.
type DynamoBlockedDomainRepository struct {
	client    *dynamodb.Client
	tableName string
	metrics   *appmetrics.Metrics
}

func NewDynamoBlockedDomainRepository(client *dynamodb.Client, tableName string, metrics *appmetrics.Metrics) *DynamoBlockedDomainRepository {
	return &DynamoBlockedDomainRepository{client: client, tableName: tableName, metrics: metrics}
}

func (r *DynamoBlockedDomainRepository) AddBlockedDomain(ctx context.Context, domain *models.BlockedDomain) error {
	start := time.Now()
	defer r.observe("add_blocked_domain", start)

	av, err := attributevalue.MarshalMap(domain)
	if err != nil {
		return fmt.Errorf("marshal blocked domain: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           &r.tableName,
		Item:                av,
		ConditionExpression: stringPtr("attribute_not_exists(domainName)"),
	})
	if err != nil {
		var conditionalErr *types.ConditionalCheckFailedException
		if errors.As(err, &conditionalErr) {
			return ErrConflict
		}
		return fmt.Errorf("put blocked domain: %w", err)
	}
	return nil
}

func (r *DynamoBlockedDomainRepository) GetBlockedDomain(ctx context.Context, domainName string) (*models.BlockedDomain, error) {
	start := time.Now()
	defer r.observe("get_blocked_domain", start)

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"domainName": &types.AttributeValueMemberS{Value: domainName},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get blocked domain: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var item models.BlockedDomain
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal blocked domain: %w", err)
	}
	return &item, nil
}

func (r *DynamoBlockedDomainRepository) ListBlockedDomains(ctx context.Context, limit int32) ([]models.BlockedDomain, error) {
	start := time.Now()
	defer r.observe("list_blocked_domains", start)

	if limit <= 0 || limit > 1000 {
		limit = 200
	}

	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName: &r.tableName,
		Limit:     &limit,
	})
	if err != nil {
		return nil, fmt.Errorf("scan blocked domains: %w", err)
	}

	items := make([]models.BlockedDomain, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal blocked domains: %w", err)
	}
	return items, nil
}

func (r *DynamoBlockedDomainRepository) observe(operation string, start time.Time) {
	if r.metrics == nil {
		return
	}
	r.metrics.ObserveDynamoDB(operation, time.Since(start))
}
