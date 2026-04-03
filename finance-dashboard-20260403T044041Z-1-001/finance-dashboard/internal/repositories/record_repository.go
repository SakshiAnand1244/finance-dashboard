package repositories

import (
	"context"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RecordRepository interface {
	Create(ctx context.Context, record *models.RecordEntity) apperrors.AppError
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.RecordEntity, apperrors.AppError)
	GetAll(ctx context.Context, params *models.InternalFetchRecords) ([]*models.RecordEntity, int64, apperrors.AppError)
	Update(ctx context.Context, id primitive.ObjectID, update map[string]interface{}) (*models.RecordEntity, apperrors.AppError)
	SoftDelete(ctx context.Context, id primitive.ObjectID, deletedBy string) apperrors.AppError
	GetSummary(ctx context.Context) (*models.DashboardSummary, apperrors.AppError)
	GetCategorySummary(ctx context.Context, recordType constants.RecordType) ([]*models.CategorySummary, apperrors.AppError)
	GetMonthlyTrends(ctx context.Context, months int) ([]*models.TrendData, apperrors.AppError)
	GetRecentRecords(ctx context.Context, limit int) ([]*models.RecordEntity, apperrors.AppError)
}
