package models

// APIKey stores hashed API key material and authorization metadata.
type APIKey struct {
	APIKeyID      string   `json:"apiKeyId" dynamodbav:"apiKeyId"`
	WorkspaceID   string   `json:"workspaceId" dynamodbav:"workspaceId"`
	OrgID         string   `json:"orgId" dynamodbav:"orgId"`
	UserID        string   `json:"userId" dynamodbav:"userId"`
	Role          string   `json:"role" dynamodbav:"role"`
	Scopes        []string `json:"scopes" dynamodbav:"scopes"`
	SecretHash    string   `json:"-" dynamodbav:"secretHash"`
	SecretSalt    string   `json:"-" dynamodbav:"secretSalt"`
	CreatedAt     int64    `json:"createdAt" dynamodbav:"createdAt"`
	ExpiresAt     *int64   `json:"expiresAt,omitempty" dynamodbav:"expiresAt,omitempty"`
	LastRotatedAt *int64   `json:"lastRotatedAt,omitempty" dynamodbav:"lastRotatedAt,omitempty"`
	RotatedFrom   *string  `json:"rotatedFrom,omitempty" dynamodbav:"rotatedFrom,omitempty"`
	IsActive      bool     `json:"isActive" dynamodbav:"isActive"`
}

type APIKeyCreateRequest struct {
	UserID      string   `json:"userId" binding:"required"`
	WorkspaceID string   `json:"workspaceId" binding:"required"`
	OrgID       string   `json:"orgId" binding:"required"`
	Role        string   `json:"role" binding:"required,oneof=admin analyst developer"`
	Scopes      []string `json:"scopes" binding:"required,min=1"`
	TTLSeconds  int64    `json:"ttlSeconds,omitempty"`
}

type APIKeyRotateRequest struct {
	TTLSeconds int64 `json:"ttlSeconds,omitempty"`
}

type APIKeyResponse struct {
	APIKeyID      string   `json:"apiKeyId"`
	WorkspaceID   string   `json:"workspaceId"`
	OrgID         string   `json:"orgId"`
	UserID        string   `json:"userId"`
	Role          string   `json:"role"`
	Scopes        []string `json:"scopes"`
	CreatedAt     int64    `json:"createdAt"`
	ExpiresAt     *int64   `json:"expiresAt,omitempty"`
	LastRotatedAt *int64   `json:"lastRotatedAt,omitempty"`
	IsActive      bool     `json:"isActive"`
}

type APIKeyIssueResponse struct {
	APIKeyResponse
	PlaintextKey string `json:"plaintextKey"`
}
