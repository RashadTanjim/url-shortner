package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	appmetrics "github.com/rashad-admin/url-shortner/backend/internal/metrics"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// DynamoWorkspaceRepository implements WorkspaceRepository.
type DynamoWorkspaceRepository struct {
	client         *dynamodb.Client
	workspaceTable string
	memberTable    string
	metrics        *appmetrics.Metrics
}

func NewDynamoWorkspaceRepository(client *dynamodb.Client, workspaceTable, memberTable string, metrics *appmetrics.Metrics) *DynamoWorkspaceRepository {
	return &DynamoWorkspaceRepository{
		client:         client,
		workspaceTable: workspaceTable,
		memberTable:    memberTable,
		metrics:        metrics,
	}
}

func (r *DynamoWorkspaceRepository) GetWorkspace(ctx context.Context, workspaceID string) (*models.Workspace, error) {
	start := time.Now()
	defer r.observe("get_workspace", start)

	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.workspaceTable,
		Key: map[string]types.AttributeValue{
			"workspaceId": &types.AttributeValueMemberS{Value: workspaceID},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get workspace: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var item models.Workspace
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal workspace: %w", err)
	}
	return &item, nil
}

func (r *DynamoWorkspaceRepository) GetWorkspaceMember(ctx context.Context, workspaceID, userID string) (*models.WorkspaceMember, error) {
	start := time.Now()
	defer r.observe("get_workspace_member", start)

	key := fmt.Sprintf("%s#%s", workspaceID, userID)
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: &r.memberTable,
		Key: map[string]types.AttributeValue{
			"workspaceUserKey": &types.AttributeValueMemberS{Value: key},
		},
		ConsistentRead: boolPtr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("get workspace member: %w", err)
	}
	if len(result.Item) == 0 {
		return nil, ErrNotFound
	}

	var item models.WorkspaceMember
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("unmarshal workspace member: %w", err)
	}
	return &item, nil
}

func (r *DynamoWorkspaceRepository) observe(operation string, start time.Time) {
	if r.metrics == nil {
		return
	}
	r.metrics.ObserveDynamoDB(operation, time.Since(start))
}
