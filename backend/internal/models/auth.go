package models

import "strings"

// Role represents workspace access level.
type Role string

const (
	RoleAdmin     Role = "admin"
	RoleAnalyst   Role = "analyst"
	RoleDeveloper Role = "developer"
)

func (r Role) String() string {
	return string(r)
}

func NormalizeRole(raw string) Role {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case RoleAdmin.String():
		return RoleAdmin
	case RoleAnalyst.String():
		return RoleAnalyst
	case RoleDeveloper.String():
		return RoleDeveloper
	default:
		return RoleDeveloper
	}
}

func RolePriority(role Role) int {
	switch role {
	case RoleAdmin:
		return 300
	case RoleAnalyst:
		return 200
	case RoleDeveloper:
		return 100
	default:
		return 0
	}
}

// Principal is the authenticated enterprise identity.
type Principal struct {
	APIKeyID    string   `json:"apiKeyId"`
	UserID      string   `json:"userId"`
	OrgID       string   `json:"orgId"`
	WorkspaceID string   `json:"workspaceId"`
	Role        Role     `json:"role"`
	Scopes      []string `json:"scopes"`
}

func (p Principal) HasScope(scope string) bool {
	for _, candidate := range p.Scopes {
		if strings.EqualFold(strings.TrimSpace(candidate), strings.TrimSpace(scope)) {
			return true
		}
	}
	return false
}

func (p Principal) IsAtLeast(role Role) bool {
	return RolePriority(p.Role) >= RolePriority(role)
}
