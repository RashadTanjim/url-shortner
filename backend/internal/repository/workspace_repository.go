package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// WorkspaceRepository provides workspace and membership lookups.
type WorkspaceRepository interface {
	GetWorkspace(ctx context.Context, workspaceID string) (*models.Workspace, error)
	GetWorkspaceMember(ctx context.Context, workspaceID, userID string) (*models.WorkspaceMember, error)
}
