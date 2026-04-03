package repositories

import (
	"context"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"finance-dashboard/pkg/database"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserRepositoryImpl struct {
	db         *database.DB
	collection *mongo.Collection
}

func NewUserRepositoryImpl(db *database.DB) *UserRepositoryImpl {
	return &UserRepositoryImpl{
		db:         db,
		collection: db.Collection(constants.COLLECTION_USERS),
	}
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user *models.UserEntity) apperrors.AppError {
	_, err := r.collection.InsertOne(ctx, user)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return apperrors.ValidationErrorWithCodeMsg(apperrors.UserEmailExists, "User with this email already exists")
		}
		slog.Error("failed to insert user", "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to create user", err)
	}
	return nil
}

func (r *UserRepositoryImpl) GetByID(ctx context.Context, id primitive.ObjectID) (*models.UserEntity, apperrors.AppError) {
	filter := bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}

	var user models.UserEntity
	err := r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, apperrors.NotFoundErrorWithCode(apperrors.UserNotFound)
		}
		slog.Error("failed to get user by ID", "id", id.Hex(), "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to fetch user", err)
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*models.UserEntity, apperrors.AppError) {
	filter := bson.M{"email": email, "deleted_at": bson.M{"$exists": false}}

	var user models.UserEntity
	err := r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, apperrors.NotFoundErrorWithCode(apperrors.UserNotFound)
		}
		slog.Error("failed to get user by email", "email", email, "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to fetch user", err)
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetAll(ctx context.Context, params *models.InternalFetchUsers) ([]*models.UserEntity, int64, apperrors.AppError) {
	filter := bson.M{"deleted_at": bson.M{"$exists": false}}

	if params.Status != "" {
		filter["status"] = params.Status
	}
	if params.Role != "" {
		filter["role"] = params.Role
	}
	if params.Search != "" {
		escapedSearch := utils.EscapeRegex(params.Search)
		filter["$or"] = bson.A{
			bson.M{"email": bson.M{"$regex": escapedSearch, "$options": "i"}},
			bson.M{"first_name": bson.M{"$regex": escapedSearch, "$options": "i"}},
			bson.M{"last_name": bson.M{"$regex": escapedSearch, "$options": "i"}},
		}
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		slog.Error("failed to count users", "error", err)
		return nil, 0, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to count users", err)
	}

	if total == 0 {
		return []*models.UserEntity{}, 0, nil
	}

	offset := int64((params.Page - 1) * params.PerPage)
	opts := options.Find().
		SetSkip(offset).
		SetLimit(int64(params.PerPage)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		slog.Error("failed to query users", "error", err)
		return nil, 0, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to query users", err)
	}
	defer cursor.Close(ctx)

	var users []*models.UserEntity
	if err := cursor.All(ctx, &users); err != nil {
		slog.Error("failed to decode users", "error", err)
		return nil, 0, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to decode users", err)
	}

	return users, total, nil
}

func (r *UserRepositoryImpl) Update(ctx context.Context, id primitive.ObjectID, updateFields map[string]interface{}) (*models.UserEntity, apperrors.AppError) {
	filter := bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}
	update := bson.M{"$set": updateFields}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var user models.UserEntity
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, apperrors.NotFoundErrorWithCode(apperrors.UserNotFound)
		}
		if mongo.IsDuplicateKeyError(err) {
			return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.UserEmailExists, "User with this email already exists")
		}
		slog.Error("failed to update user", "id", id.Hex(), "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to update user", err)
	}
	return &user, nil
}

func (r *UserRepositoryImpl) UpdateStatus(ctx context.Context, id primitive.ObjectID, status constants.Status, updatedBy string) (*models.UserEntity, apperrors.AppError) {
	now := time.Now().UTC()
	updateFields := map[string]interface{}{
		"status":     status,
		"updated_at": now,
		"updated_by": updatedBy,
	}
	return r.Update(ctx, id, updateFields)
}

func (r *UserRepositoryImpl) UpdateRole(ctx context.Context, id primitive.ObjectID, role constants.Role, updatedBy string) (*models.UserEntity, apperrors.AppError) {
	now := time.Now().UTC()
	updateFields := map[string]interface{}{
		"role":       role,
		"updated_at": now,
		"updated_by": updatedBy,
	}
	return r.Update(ctx, id, updateFields)
}
