package models

// URL represents the primary shortened URL item stored in DynamoDB.
type URL struct {
	ShortCode      string  `json:"shortCode" dynamodbav:"shortCode"`
	LookupKey      string  `json:"lookupKey" dynamodbav:"lookupKey"`
	Domain         *string `json:"domain,omitempty" dynamodbav:"domain,omitempty"`
	OriginalURL    string  `json:"originalUrl" dynamodbav:"originalUrl"`
	CreatedAt      int64   `json:"createdAt" dynamodbav:"createdAt"`
	UpdatedAt      *int64  `json:"updatedAt,omitempty" dynamodbav:"updatedAt,omitempty"`
	ExpiresAt      *int64  `json:"expiresAt,omitempty" dynamodbav:"expiresAt,omitempty"`
	UserID         string  `json:"userId" dynamodbav:"userId"`
	OrgID          string  `json:"orgId" dynamodbav:"orgId"`
	WorkspaceID    string  `json:"workspaceId" dynamodbav:"workspaceId"`
	ClickCount     int64   `json:"clickCount" dynamodbav:"clickCount"`
	IsActive       bool    `json:"isActive" dynamodbav:"isActive"`
	RedirectType   int     `json:"redirectType" dynamodbav:"redirectType"`
	PasswordHash   *string `json:"-" dynamodbav:"passwordHash,omitempty"`
	OneTime        bool    `json:"oneTime" dynamodbav:"oneTime"`
	ConsumedAt     *int64  `json:"consumedAt,omitempty" dynamodbav:"consumedAt,omitempty"`
	RiskScore      int     `json:"riskScore" dynamodbav:"riskScore"`
	RiskAssessment string  `json:"riskAssessment" dynamodbav:"riskAssessment"`
}

type ShortenURLRequest struct {
	OriginalURL  string  `json:"originalUrl" binding:"required,url"`
	CustomAlias  string  `json:"customAlias,omitempty"`
	CustomDomain *string `json:"customDomain,omitempty"`
	TTLSeconds   int64   `json:"ttlSeconds,omitempty"`
	ExpiresAt    *int64  `json:"expiresAt,omitempty"`
	RedirectType int     `json:"redirectType,omitempty"`
	// #nosec G117 -- expected API input field for optional link password.
	Password *string `json:"password,omitempty"`
	OneTime  bool    `json:"oneTime,omitempty"`
}

type ShortenURLResponse struct {
	ShortCode    string  `json:"shortCode"`
	ShortURL     string  `json:"shortUrl"`
	OriginalURL  string  `json:"originalUrl"`
	CreatedAt    int64   `json:"createdAt"`
	UpdatedAt    *int64  `json:"updatedAt,omitempty"`
	ClickCount   int64   `json:"clickCount"`
	ExpiresAt    *int64  `json:"expiresAt,omitempty"`
	IsActive     bool    `json:"isActive"`
	Domain       *string `json:"domain,omitempty"`
	OneTime      bool    `json:"oneTime"`
	RiskScore    int     `json:"riskScore"`
	RequiresAuth bool    `json:"requiresAuth"`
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

type UpdateURLRequest struct {
	OriginalURL *string `json:"originalUrl,omitempty"`
	ExpiresAt   *int64  `json:"expiresAt,omitempty"`
}

type LinkPasswordValidationRequest struct {
	// #nosec G117 -- expected API input field for password verification flow.
	Password string `json:"password" binding:"required"`
}
