package models

// URL represents the primary shortened URL item stored in DynamoDB.
type URL struct {
	ShortCode    string `json:"shortCode" dynamodbav:"shortCode"`
	OriginalURL  string `json:"originalUrl" dynamodbav:"originalUrl"`
	CreatedAt    int64  `json:"createdAt" dynamodbav:"createdAt"`
	ExpiresAt    *int64 `json:"expiresAt,omitempty" dynamodbav:"expiresAt,omitempty"`
	UserID       string `json:"userId" dynamodbav:"userId"`
	ClickCount   int64  `json:"clickCount" dynamodbav:"clickCount"`
	IsActive     bool   `json:"isActive" dynamodbav:"isActive"`
	RedirectType int    `json:"redirectType" dynamodbav:"redirectType"`
}

type ShortenURLRequest struct {
	OriginalURL  string `json:"originalUrl" binding:"required,url"`
	CustomAlias  string `json:"customAlias,omitempty"`
	TTLSeconds   int64  `json:"ttlSeconds,omitempty"`
	ExpiresAt    *int64 `json:"expiresAt,omitempty"`
	RedirectType int    `json:"redirectType,omitempty"`
}

type ShortenURLResponse struct {
	ShortCode   string `json:"shortCode"`
	ShortURL    string `json:"shortUrl"`
	OriginalURL string `json:"originalUrl"`
	CreatedAt   int64  `json:"createdAt"`
	ClickCount  int64  `json:"clickCount"`
	ExpiresAt   *int64 `json:"expiresAt,omitempty"`
}

type BulkShortenRequest struct {
	URLs []ShortenURLRequest `json:"urls" binding:"required,min=1,max=100"`
}

type BulkShortenItem struct {
	ShortenURLResponse
	Error string `json:"error,omitempty"`
}

type BulkShortenResponse struct {
	Results []BulkShortenItem `json:"results"`
}
