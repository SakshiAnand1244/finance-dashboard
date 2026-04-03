package repositories

import (
	"context"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.UserEntity) apperrors.AppError
	GetByID(ctx context.Context, id primitive.ObjectID) (*models.UserEntity, apperrors.AppError)
	GetByEmail(ctx context.Context, email string) (*models.UserEntity, apperrors.AppError)
	GetAll(ctx context.Context, params *models.InternalFetchUsers) ([]*models.UserEntity, int64, apperrors.AppError)
	Update(ctx context.Context, id primitive.ObjectID, update map[string]interface{}) (*models.UserEntity, apperrors.AppError)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status constants.Status, updatedBy string) (*models.UserEntity, apperrors.AppError)
	UpdateRole(ctx context.Context, id primitive.ObjectID, role constants.Role, updatedBy string) (*models.UserEntity, apperrors.AppError)
}
