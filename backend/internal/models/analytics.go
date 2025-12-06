package models

// ClickEvent is stored in the click_events DynamoDB table.
type ClickEvent struct {
	ShortCode string `json:"shortCode" dynamodbav:"shortCode"`
	EventKey  string `json:"eventKey" dynamodbav:"eventKey"`
	Timestamp int64  `json:"timestamp" dynamodbav:"timestamp"`
	Date      string `json:"date" dynamodbav:"date"`
	IP        string `json:"ip" dynamodbav:"ip"`
	Country   string `json:"country" dynamodbav:"country"`
	UserAgent string `json:"userAgent" dynamodbav:"userAgent"`
	Referer   string `json:"referer" dynamodbav:"referer"`
	ExpiresAt int64  `json:"expiresAt" dynamodbav:"expiresAt"`
}

type TimeSeriesPoint struct {
	Bucket string `json:"bucket"`
	Total  int64  `json:"total"`
	Unique int64  `json:"unique"`
}

type MetricCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type URLAnalyticsResponse struct {
	ShortCode    string            `json:"shortCode"`
	From         int64             `json:"from"`
	To           int64             `json:"to"`
	Granularity  string            `json:"granularity"`
	TotalClicks  int64             `json:"totalClicks"`
	UniqueClicks int64             `json:"uniqueClicks"`
	TimeSeries   []TimeSeriesPoint `json:"timeSeries"`
	TopCountries []MetricCount     `json:"topCountries"`
	TopReferrers []MetricCount     `json:"topReferrers"`
}
