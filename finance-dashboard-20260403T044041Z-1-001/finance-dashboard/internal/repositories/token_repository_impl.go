package repositories

import (
	"context"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"finance-dashboard/pkg/database"
	"log/slog"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type TokenRepositoryImpl struct {
	db         *database.DB
	collection *mongo.Collection
}

func NewTokenRepositoryImpl(db *database.DB) *TokenRepositoryImpl {
	return &TokenRepositoryImpl{
		db:         db,
		collection: db.Collection(constants.COLLECTION_REFRESH_TOKENS),
	}
}

func (r *TokenRepositoryImpl) Create(ctx context.Context, token *models.RefreshTokenEntity) apperrors.AppError {
	_, err := r.collection.InsertOne(ctx, token)
	if err != nil {
		slog.Error("failed to insert refresh token", "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to store refresh token", err)
	}
	return nil
}

func (r *TokenRepositoryImpl) GetByToken(ctx context.Context, token string) (*models.RefreshTokenEntity, apperrors.AppError) {
	filter := bson.M{"token": token}

	var refreshToken models.RefreshTokenEntity
	err := r.collection.FindOne(ctx, filter).Decode(&refreshToken)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, apperrors.NotFoundErrorWithCode(apperrors.RefreshTokenNotFound)
		}
		slog.Error("failed to get refresh token", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to fetch refresh token", err)
	}
	return &refreshToken, nil
}

func (r *TokenRepositoryImpl) DeleteByToken(ctx context.Context, token string) apperrors.AppError {
	filter := bson.M{"token": token}
	_, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		slog.Error("failed to delete refresh token", "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to delete refresh token", err)
	}
	return nil
}

func (r *TokenRepositoryImpl) DeleteAllByUserID(ctx context.Context, userID primitive.ObjectID) apperrors.AppError {
	filter := bson.M{"user_id": userID}
	_, err := r.collection.DeleteMany(ctx, filter)
	if err != nil {
		slog.Error("failed to delete all refresh tokens for user", "user_id", userID.Hex(), "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to delete refresh tokens", err)
	}
	return nil
}
