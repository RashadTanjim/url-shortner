package service

import "github.com/rashad-admin/url-shortner/backend/internal/models"

// RBACService evaluates role and scope permissions.
type RBACService struct{}

func NewRBACService() *RBACService {
	return &RBACService{}
}

func (s *RBACService) RequireRole(principal *models.Principal, minimum models.Role) bool {
	if principal == nil {
		return false
	}
	return principal.IsAtLeast(minimum)
}

func (s *RBACService) RequireScopes(principal *models.Principal, scopes ...string) bool {
	if principal == nil {
		return false
	}
	for _, scope := range scopes {
		if !principal.HasScope(scope) {
			return false
		}
	}
	return true
}
