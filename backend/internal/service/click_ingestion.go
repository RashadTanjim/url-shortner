package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/kinesis"
	kinesistypes "github.com/aws/aws-sdk-go-v2/service/kinesis/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ClickEventPayload represents an async click ingestion message.
type ClickEventPayload struct {
	EventID        string `json:"eventId"`
	ShortCode      string `json:"shortCode"`
	LookupKey      string `json:"lookupKey"`
	IP             string `json:"ip"`
	UserAgent      string `json:"userAgent"`
	Referer        string `json:"referer"`
	CorrelationID  string `json:"correlationId"`
	IsBot          bool   `json:"isBot"`
	OccurredAtUnix int64  `json:"occurredAtUnix"`
}

func NewClickEventPayload(shortCode, lookupKey, ip, userAgent, referer, correlationID string, isBot bool) ClickEventPayload {
	return ClickEventPayload{
		EventID:        uuid.NewString(),
		ShortCode:      shortCode,
		LookupKey:      lookupKey,
		IP:             ip,
		UserAgent:      userAgent,
		Referer:        referer,
		CorrelationID:  correlationID,
		IsBot:          isBot,
		OccurredAtUnix: time.Now().UTC().Unix(),
	}
}

// ClickEventIngestion handles asynchronous click delivery.
type ClickEventIngestion interface {
	Start(ctx context.Context, handler func(context.Context, ClickEventPayload) error)
	Publish(ctx context.Context, payload ClickEventPayload) error
}

// MemoryClickIngestion stores events in a local buffered channel.
type MemoryClickIngestion struct {
	queue     chan ClickEventPayload
	workers   int
	logger    *zap.Logger
	startOnce sync.Once
}

func NewMemoryClickIngestion(bufferSize, workers int, logger *zap.Logger) *MemoryClickIngestion {
	if bufferSize <= 0 {
		bufferSize = 5000
	}
	if workers <= 0 {
		workers = 2
	}
	return &MemoryClickIngestion{
		queue:   make(chan ClickEventPayload, bufferSize),
		workers: workers,
		logger:  logger,
	}
}

func (m *MemoryClickIngestion) Start(ctx context.Context, handler func(context.Context, ClickEventPayload) error) {
	m.startOnce.Do(func() {
		for worker := 0; worker < m.workers; worker++ {
			go func() {
				for {
					select {
					case <-ctx.Done():
						return
					case payload := <-m.queue:
						if err := handler(ctx, payload); err != nil {
							m.logger.Warn("memory ingestion handler failed", zap.Error(err), zap.String("eventId", payload.EventID))
						}
					}
				}
			}()
		}
	})
}

func (m *MemoryClickIngestion) Publish(ctx context.Context, payload ClickEventPayload) error {
	select {
	case m.queue <- payload:
		return nil
	default:
		return fmt.Errorf("click ingestion queue is full")
	}
}

// SQSClickIngestion publishes and consumes click events via SQS.
type SQSClickIngestion struct {
	client    *sqs.Client
	queueURL  string
	workers   int
	logger    *zap.Logger
	startOnce sync.Once
}

func NewSQSClickIngestion(client *sqs.Client, queueURL string, workers int, logger *zap.Logger) *SQSClickIngestion {
	if workers <= 0 {
		workers = 2
	}
	return &SQSClickIngestion{client: client, queueURL: strings.TrimSpace(queueURL), workers: workers, logger: logger}
}

func (s *SQSClickIngestion) Start(ctx context.Context, handler func(context.Context, ClickEventPayload) error) {
	if s.client == nil || s.queueURL == "" {
		return
	}
	s.startOnce.Do(func() {
		for i := 0; i < s.workers; i++ {
			go s.poll(ctx, handler)
		}
	})
}

func (s *SQSClickIngestion) Publish(ctx context.Context, payload ClickEventPayload) error {
	if s.client == nil || s.queueURL == "" {
		return fmt.Errorf("sqs ingestion not configured")
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal sqs payload: %w", err)
	}
	messageBody := string(body)

	_, err = s.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    &s.queueURL,
		MessageBody: &messageBody,
	})
	if err != nil {
		return fmt.Errorf("send sqs message: %w", err)
	}
	return nil
}

func (s *SQSClickIngestion) poll(ctx context.Context, handler func(context.Context, ClickEventPayload) error) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		result, err := s.client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{
			QueueUrl:            &s.queueURL,
			MaxNumberOfMessages: 10,
			WaitTimeSeconds:     15,
		})
		if err != nil {
			s.logger.Warn("receive sqs messages failed", zap.Error(err))
			time.Sleep(2 * time.Second)
			continue
		}

		for _, message := range result.Messages {
			if message.Body == nil {
				continue
			}
			var payload ClickEventPayload
			if err := json.Unmarshal([]byte(*message.Body), &payload); err != nil {
				s.logger.Warn("invalid sqs click payload", zap.Error(err))
				continue
			}
			if err := handler(ctx, payload); err != nil {
				s.logger.Warn("sqs click handler failed", zap.Error(err), zap.String("eventId", payload.EventID))
				continue
			}
			if message.ReceiptHandle != nil {
				_, err := s.client.DeleteMessage(ctx, &sqs.DeleteMessageInput{
					QueueUrl:      &s.queueURL,
					ReceiptHandle: message.ReceiptHandle,
				})
				if err != nil {
					s.logger.Warn("delete sqs message failed", zap.Error(err))
				}
			}
		}
	}
}

// KinesisClickIngestion publishes click events to Kinesis.
type KinesisClickIngestion struct {
	client     *kinesis.Client
	streamName string
	logger     *zap.Logger
	startOnce  sync.Once
}

func NewKinesisClickIngestion(client *kinesis.Client, streamName string, logger *zap.Logger) *KinesisClickIngestion {
	return &KinesisClickIngestion{client: client, streamName: strings.TrimSpace(streamName), logger: logger}
}

func (k *KinesisClickIngestion) Start(ctx context.Context, handler func(context.Context, ClickEventPayload) error) {
	if k.client == nil || k.streamName == "" {
		return
	}
	k.startOnce.Do(func() {
		go k.poll(ctx, handler)
	})
}

func (k *KinesisClickIngestion) Publish(ctx context.Context, payload ClickEventPayload) error {
	if k.client == nil || k.streamName == "" {
		return fmt.Errorf("kinesis ingestion not configured")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal kinesis payload: %w", err)
	}
	partitionKey := payload.ShortCode
	if partitionKey == "" {
		partitionKey = payload.EventID
	}

	_, err = k.client.PutRecord(ctx, &kinesis.PutRecordInput{
		StreamName:   &k.streamName,
		PartitionKey: &partitionKey,
		Data:         body,
	})
	if err != nil {
		return fmt.Errorf("put kinesis record: %w", err)
	}
	return nil
}

func (k *KinesisClickIngestion) poll(ctx context.Context, handler func(context.Context, ClickEventPayload) error) {
	refreshTicker := time.NewTicker(time.Minute)
	pollTicker := time.NewTicker(2 * time.Second)
	defer refreshTicker.Stop()
	defer pollTicker.Stop()

	iterators := map[string]*string{}
	if refreshed, err := k.refreshShardIterators(ctx, iterators); err != nil {
		k.logger.Warn("initial kinesis shard refresh failed", zap.Error(err), zap.String("stream", k.streamName))
	} else {
		iterators = refreshed
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-refreshTicker.C:
			refreshed, err := k.refreshShardIterators(ctx, iterators)
			if err != nil {
				k.logger.Warn("kinesis shard refresh failed", zap.Error(err), zap.String("stream", k.streamName))
			} else {
				iterators = refreshed
			}
		case <-pollTicker.C:
			if len(iterators) == 0 {
				refreshed, err := k.refreshShardIterators(ctx, iterators)
				if err != nil {
					k.logger.Warn("kinesis shard refresh failed", zap.Error(err), zap.String("stream", k.streamName))
					continue
				}
				iterators = refreshed
				if len(iterators) == 0 {
					continue
				}
			}

			for shardID, shardIterator := range iterators {
				if shardIterator == nil || strings.TrimSpace(*shardIterator) == "" {
					next, err := k.getShardIterator(ctx, shardID)
					if err != nil {
						k.logger.Warn("get kinesis shard iterator failed", zap.Error(err), zap.String("shardId", shardID))
						continue
					}
					iterators[shardID] = next
					shardIterator = next
					if shardIterator == nil || strings.TrimSpace(*shardIterator) == "" {
						continue
					}
				}

				limit := int32(500)
				output, err := k.client.GetRecords(ctx, &kinesis.GetRecordsInput{
					ShardIterator: shardIterator,
					Limit:         &limit,
				})
				if err != nil {
					var expiredErr *kinesistypes.ExpiredIteratorException
					if !isContextError(err) && !errors.As(err, &expiredErr) {
						k.logger.Warn("kinesis get records failed", zap.Error(err), zap.String("shardId", shardID))
					}
					iterators[shardID] = nil
					continue
				}

				iterators[shardID] = output.NextShardIterator
				for _, record := range output.Records {
					if len(record.Data) == 0 {
						continue
					}
					var payload ClickEventPayload
					if err := json.Unmarshal(record.Data, &payload); err != nil {
						k.logger.Warn("invalid kinesis click payload", zap.Error(err))
						continue
					}
					if err := handler(ctx, payload); err != nil {
						k.logger.Warn("kinesis click handler failed", zap.Error(err), zap.String("eventId", payload.EventID))
					}
				}
			}
		}
	}
}

func (k *KinesisClickIngestion) refreshShardIterators(ctx context.Context, existing map[string]*string) (map[string]*string, error) {
	shardIDs, err := k.listShards(ctx)
	if err != nil {
		return nil, err
	}

	refreshed := make(map[string]*string, len(shardIDs))
	for _, shardID := range shardIDs {
		if existing != nil {
			if iterator, ok := existing[shardID]; ok {
				refreshed[shardID] = iterator
				continue
			}
		}
		iterator, err := k.getShardIterator(ctx, shardID)
		if err != nil {
			k.logger.Warn("unable to create shard iterator", zap.Error(err), zap.String("shardId", shardID))
			continue
		}
		refreshed[shardID] = iterator
	}

	return refreshed, nil
}

func (k *KinesisClickIngestion) listShards(ctx context.Context) ([]string, error) {
	shardIDs := []string{}
	var nextToken *string

	for {
		input := &kinesis.ListShardsInput{}
		if nextToken == nil {
			input.StreamName = &k.streamName
		} else {
			input.NextToken = nextToken
		}
		output, err := k.client.ListShards(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("list shards: %w", err)
		}

		for _, shard := range output.Shards {
			if shard.ShardId == nil || strings.TrimSpace(*shard.ShardId) == "" {
				continue
			}
			shardIDs = append(shardIDs, *shard.ShardId)
		}

		if output.NextToken == nil || strings.TrimSpace(*output.NextToken) == "" {
			break
		}
		nextToken = output.NextToken
	}
	return shardIDs, nil
}

func (k *KinesisClickIngestion) getShardIterator(ctx context.Context, shardID string) (*string, error) {
	output, err := k.client.GetShardIterator(ctx, &kinesis.GetShardIteratorInput{
		StreamName:        &k.streamName,
		ShardId:           &shardID,
		ShardIteratorType: kinesistypes.ShardIteratorTypeLatest,
	})
	if err != nil {
		return nil, fmt.Errorf("get shard iterator: %w", err)
	}
	return output.ShardIterator, nil
}

func isContextError(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
