package repositories

import (
	"context"
	"finance-dashboard/internal/models"
	apperrors "finance-dashboard/internal/utils/errors"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TokenRepository interface {
	Create(ctx context.Context, token *models.RefreshTokenEntity) apperrors.AppError
	GetByToken(ctx context.Context, token string) (*models.RefreshTokenEntity, apperrors.AppError)
	DeleteByToken(ctx context.Context, token string) apperrors.AppError
	DeleteAllByUserID(ctx context.Context, userID primitive.ObjectID) apperrors.AppError
}
