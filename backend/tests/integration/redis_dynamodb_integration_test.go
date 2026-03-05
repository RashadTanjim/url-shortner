//go:build integration

package integration

import (
	"context"
	"fmt"
	"os/exec"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/rashad-admin/url-shortner/backend/internal/models"
	"github.com/rashad-admin/url-shortner/backend/internal/repository"
	"github.com/rashad-admin/url-shortner/backend/internal/service"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"
)

func TestIntegrationCreateAndResolveURL(t *testing.T) {
	ctx := context.Background()
	if !dockerAvailable(ctx) {
		t.Skip("docker daemon is not available; skipping integration test")
	}

	redisContainer, redisAddr := startRedisContainer(t, ctx)
	defer func() {
		_ = redisContainer.Terminate(ctx)
	}()

	dynamoContainer, dynamoEndpoint := startDynamoDBContainer(t, ctx)
	defer func() {
		_ = dynamoContainer.Terminate(ctx)
	}()

	client := newDynamoClient(t, ctx, dynamoEndpoint)
	createURLsTable(t, ctx, client, "urls_integration")

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer redisClient.Close()

	cacheRepo := repository.NewRedisCacheRepository(redisClient, zap.NewNop())
	urlRepo := repository.NewDynamoURLRepository(client, "urls_integration", "userId-index", "lookupKey-index", zap.NewNop(), nil)
	urlSvc := service.NewURLService(urlRepo, "http://localhost:8080", "localhost:8080", zap.NewNop(), cacheRepo, cacheRepo, nil, nil, nil)

	created, err := urlSvc.CreateShortURL(ctx, models.ShortenURLRequest{
		OriginalURL: "https://integration.example.com/path",
		CustomAlias: "intg-001",
	}, &models.Principal{
		UserID:      "user-1",
		OrgID:       "org-1",
		WorkspaceID: "ws-1",
		Role:        models.RoleDeveloper,
	})
	require.NoError(t, err)
	require.Equal(t, "intg-001", created.ShortCode)

	resolved, err := urlSvc.ResolveShortURL(ctx, "intg-001", "localhost:8080", "")
	require.NoError(t, err)
	require.Equal(t, "https://integration.example.com/path", resolved.OriginalURL)
}

func startRedisContainer(t *testing.T, ctx context.Context) (testcontainers.Container, string) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Skipf("skipping integration test: testcontainers unavailable (%v)", recovered)
		}
	}()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7.4-alpine",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForListeningPort("6379/tcp"),
		},
		Started: true,
	})
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "6379/tcp")
	require.NoError(t, err)

	return container, fmt.Sprintf("%s:%s", host, port.Port())
}

func startDynamoDBContainer(t *testing.T, ctx context.Context) (testcontainers.Container, string) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Skipf("skipping integration test: testcontainers unavailable (%v)", recovered)
		}
	}()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "amazon/dynamodb-local:latest",
			ExposedPorts: []string{"8000/tcp"},
			Cmd:          []string{"-jar", "DynamoDBLocal.jar", "-sharedDb"},
			WaitingFor:   wait.ForListeningPort("8000/tcp"),
		},
		Started: true,
	})
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "8000/tcp")
	require.NoError(t, err)

	return container, fmt.Sprintf("http://%s:%s", host, port.Port())
}

func newDynamoClient(t *testing.T, ctx context.Context, endpoint string) *dynamodb.Client {
	t.Helper()

	resolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		if service == dynamodb.ServiceID {
			return aws.Endpoint{URL: endpoint, SigningRegion: "us-east-1", HostnameImmutable: true}, nil
		}
		return aws.Endpoint{}, &aws.EndpointNotFoundError{}
	})

	cfg, err := awsconfig.LoadDefaultConfig(
		ctx,
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("dummy", "dummy", "")),
		awsconfig.WithEndpointResolverWithOptions(resolver),
	)
	require.NoError(t, err)

	return dynamodb.NewFromConfig(cfg)
}

func createURLsTable(t *testing.T, ctx context.Context, client *dynamodb.Client, tableName string) {
	t.Helper()

	_, err := client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: &tableName,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("shortCode"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("userId"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("lookupKey"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("shortCode"), KeyType: types.KeyTypeHash},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String("userId-index"),
				KeySchema: []types.KeySchemaElement{
					{AttributeName: aws.String("userId"), KeyType: types.KeyTypeHash},
				},
				Projection: &types.Projection{ProjectionType: types.ProjectionTypeAll},
			},
			{
				IndexName: aws.String("lookupKey-index"),
				KeySchema: []types.KeySchemaElement{
					{AttributeName: aws.String("lookupKey"), KeyType: types.KeyTypeHash},
				},
				Projection: &types.Projection{ProjectionType: types.ProjectionTypeAll},
			},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	require.NoError(t, err)

	waiter := dynamodb.NewTableExistsWaiter(client)
	require.NoError(t, waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: &tableName}, 30*time.Second))
}

func dockerAvailable(ctx context.Context) bool {
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(checkCtx, "docker", "info")
	return cmd.Run() == nil
}
