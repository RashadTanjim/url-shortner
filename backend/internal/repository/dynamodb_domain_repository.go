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

// DynamoDomainRepository implements DomainRepository.
type DynamoDomainRepository struct {
	client             *dynamodb.Client
	tableName          string
	workspaceIndexName string
	metrics            *appmetrics.Metrics
}

func NewDynamoDomainRepository(client *dynamodb.Client, tableName, workspaceIndexName string, metrics *appmetrics.Metrics) *DynamoDomainRepository {
	return &DynamoDomainRepository{
		client:             client,
		tableName:          tableName,
		workspaceIndexName: workspaceIndexName,
		metrics:            metrics,
	}
}

func (r *DynamoDomainRepository) CreateDomain(ctx context.Context, domain *models.CustomDomain) error {
	start := time.Now()
	defer r.observe("create_custom_domain", start)

	av, err := attributevalue.MarshalMap(domain)
	if err != nil {
		return fmt.Errorf("marshal custom domain: %w", err)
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
		return fmt.Errorf("put custom domain: %w", err)
	}
	return nil
}

func (r *DynamoDomainRepository) GetDomain(ctx context.Context, domainName string) (*models.CustomDomain, error) {
	start := time.Now()
	defer r.observe("get_custom_domain", start)

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"domainName": &types.AttributeValueMemberS{Value: domainName},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get custom domain: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var domain models.CustomDomain
	if err := attributevalue.UnmarshalMap(result.Item, &domain); err != nil {
		return nil, fmt.Errorf("unmarshal custom domain: %w", err)
	}
	return &domain, nil
}

func (r *DynamoDomainRepository) ListDomainsByWorkspace(ctx context.Context, workspaceID string, limit int32) ([]models.CustomDomain, error) {
	start := time.Now()
	defer r.observe("list_custom_domains", start)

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
		return nil, fmt.Errorf("query custom domains: %w", err)
	}

	items := make([]models.CustomDomain, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal custom domains: %w", err)
	}
	return items, nil
}

func (r *DynamoDomainRepository) UpdateDomain(ctx context.Context, domain *models.CustomDomain) error {
	start := time.Now()
	defer r.observe("update_custom_domain", start)

	av, err := attributevalue.MarshalMap(domain)
	if err != nil {
		return fmt.Errorf("marshal custom domain update: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &r.tableName,
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("put custom domain update: %w", err)
	}
	return nil
}

func (r *DynamoDomainRepository) observe(operation string, start time.Time) {
	if r.metrics == nil {
		return
	}
	r.metrics.ObserveDynamoDB(operation, time.Since(start))
}
