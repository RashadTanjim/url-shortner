package repository

import (
	"context"

	"github.com/rashad-admin/url-shortner/backend/internal/models"
)

// ExportRepository tracks analytics export jobs.
type ExportRepository interface {
	CreateExportJob(ctx context.Context, job *models.AnalyticsExportJob) error
	GetExportJob(ctx context.Context, exportID string) (*models.AnalyticsExportJob, error)
	UpdateExportJob(ctx context.Context, job *models.AnalyticsExportJob) error
	ListExportsByWorkspace(ctx context.Context, workspaceID string, limit int32) ([]models.AnalyticsExportJob, error)
	ListScheduledDue(ctx context.Context, dueUnix int64, limit int32) ([]models.AnalyticsExportJob, error)
}
