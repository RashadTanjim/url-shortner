package models

// AnalyticsExportJob tracks export requests and delivery metadata.
type AnalyticsExportJob struct {
	ExportID      string  `json:"exportId" dynamodbav:"exportId"`
	WorkspaceID   string  `json:"workspaceId" dynamodbav:"workspaceId"`
	OrgID         string  `json:"orgId" dynamodbav:"orgId"`
	ShortCode     string  `json:"shortCode" dynamodbav:"shortCode"`
	Format        string  `json:"format" dynamodbav:"format"`
	Status        string  `json:"status" dynamodbav:"status"`
	IsScheduled   bool    `json:"isScheduled" dynamodbav:"isScheduled"`
	ScheduleEvery *int64  `json:"scheduleEvery,omitempty" dynamodbav:"scheduleEvery,omitempty"`
	NextRunAt     *int64  `json:"nextRunAt,omitempty" dynamodbav:"nextRunAt,omitempty"`
	LastRunAt     *int64  `json:"lastRunAt,omitempty" dynamodbav:"lastRunAt,omitempty"`
	RequestedAt   int64   `json:"requestedAt" dynamodbav:"requestedAt"`
	RequestedBy   string  `json:"requestedBy" dynamodbav:"requestedBy"`
	FromUnix      int64   `json:"fromUnix" dynamodbav:"fromUnix"`
	ToUnix        int64   `json:"toUnix" dynamodbav:"toUnix"`
	S3Bucket      *string `json:"s3Bucket,omitempty" dynamodbav:"s3Bucket,omitempty"`
	S3Key         *string `json:"s3Key,omitempty" dynamodbav:"s3Key,omitempty"`
	WebhookURL    *string `json:"webhookUrl,omitempty" dynamodbav:"webhookUrl,omitempty"`
	CompletedAt   *int64  `json:"completedAt,omitempty" dynamodbav:"completedAt,omitempty"`
	FailureReason *string `json:"failureReason,omitempty" dynamodbav:"failureReason,omitempty"`
}

type CreateAnalyticsExportRequest struct {
	ShortCode     string  `json:"shortCode" binding:"required"`
	From          int64   `json:"from" binding:"required"`
	To            int64   `json:"to" binding:"required"`
	Format        string  `json:"format" binding:"required,oneof=csv"`
	WebhookURL    *string `json:"webhookUrl,omitempty"`
	ScheduleEvery *int64  `json:"scheduleEvery,omitempty"`
}
