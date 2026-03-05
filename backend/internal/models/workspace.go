package models

// Workspace represents a tenant workspace under an organization.
type Workspace struct {
	WorkspaceID string `json:"workspaceId" dynamodbav:"workspaceId"`
	OrgID       string `json:"orgId" dynamodbav:"orgId"`
	Name        string `json:"name" dynamodbav:"name"`
	CreatedAt   int64  `json:"createdAt" dynamodbav:"createdAt"`
	IsActive    bool   `json:"isActive" dynamodbav:"isActive"`
}

// WorkspaceMember maps a user to a role for RBAC checks.
type WorkspaceMember struct {
	WorkspaceID string `json:"workspaceId" dynamodbav:"workspaceId"`
	UserID      string `json:"userId" dynamodbav:"userId"`
	Role        string `json:"role" dynamodbav:"role"`
	CreatedAt   int64  `json:"createdAt" dynamodbav:"createdAt"`
}
