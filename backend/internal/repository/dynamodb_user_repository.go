package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	appmetrics "github.com/rashad-admin/url-shortner/backend/internal/metrics"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// DynamoUserRepository persists portal user identities in DynamoDB.
type DynamoUserRepository struct {
	client              *dynamodb.Client
	tableName           string
	providerSubjectGSI  string
	metrics             *appmetrics.Metrics
}

func NewDynamoUserRepository(client *dynamodb.Client, tableName, providerSubjectGSI string, metrics *appmetrics.Metrics) *DynamoUserRepository {
	return &DynamoUserRepository{
		client:             client,
		tableName:          tableName,
		providerSubjectGSI: providerSubjectGSI,
		metrics:            metrics,
	}
}

func (r *DynamoUserRepository) GetUserByID(ctx context.Context, userID string) (*models.User, error) {
	start := time.Now()
	defer r.observe("get_user", start)

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.tableName,
		Key: map[string]types.AttributeValue{
			"userId": &types.AttributeValueMemberS{Value: strings.TrimSpace(userID)},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var item models.User
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal user: %w", err)
	}
	return &item, nil
}

func (r *DynamoUserRepository) GetUserByProviderSubject(ctx context.Context, provider, subject string) (*models.User, error) {
	start := time.Now()
	defer r.observe("get_user_by_provider_subject", start)

	lookup := fmt.Sprintf("%s#%s", strings.ToLower(strings.TrimSpace(provider)), strings.TrimSpace(subject))
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              &r.tableName,
		IndexName:              &r.providerSubjectGSI,
		KeyConditionExpression: stringPtr("providerSubject = :providerSubject"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":providerSubject": &types.AttributeValueMemberS{Value: lookup},
		},
		Limit: int32Ptr(1),
	})
	if err != nil {
		return nil, fmt.Errorf("query user by provider subject: %w", err)
	}
	if len(result.Items) == 0 {
		return nil, ErrNotFound
	}

	items := make([]models.User, 0, len(result.Items))
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		return nil, fmt.Errorf("unmarshal provider subject users: %w", err)
	}
	if len(items) == 0 {
		return nil, ErrNotFound
	}
	return &items[0], nil
}

func (r *DynamoUserRepository) UpsertUser(ctx context.Context, user *models.User) error {
	start := time.Now()
	defer r.observe("upsert_user", start)

	av, err := attributevalue.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}

	if _, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &r.tableName,
		Item:      av,
	}); err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}

	return nil
}

func (r *DynamoUserRepository) observe(operation string, start time.Time) {
	if r.metrics == nil {
		return
	}
	r.metrics.ObserveDynamoDB(operation, time.Since(start))
}
