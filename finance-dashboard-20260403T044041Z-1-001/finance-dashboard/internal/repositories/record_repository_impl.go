package repositories

import (
	"context"
	"finance-dashboard/internal/models"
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

type RecordRepositoryImpl struct {
	db         *database.DB
	collection *mongo.Collection
}

func NewRecordRepositoryImpl(db *database.DB) *RecordRepositoryImpl {
	return &RecordRepositoryImpl{
		db:         db,
		collection: db.Collection(constants.COLLECTION_RECORDS),
	}
}

func (r *RecordRepositoryImpl) Create(ctx context.Context, record *models.RecordEntity) apperrors.AppError {
	_, err := r.collection.InsertOne(ctx, record)
	if err != nil {
		slog.Error("failed to insert record", "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to create record", err)
	}
	return nil
}

func (r *RecordRepositoryImpl) GetByID(ctx context.Context, id primitive.ObjectID) (*models.RecordEntity, apperrors.AppError) {
	filter := bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}

	var record models.RecordEntity
	err := r.collection.FindOne(ctx, filter).Decode(&record)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, apperrors.NotFoundErrorWithCode(apperrors.RecordNotFound)
		}
		slog.Error("failed to get record by ID", "id", id.Hex(), "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to fetch record", err)
	}
	return &record, nil
}

func (r *RecordRepositoryImpl) GetAll(ctx context.Context, params *models.InternalFetchRecords) ([]*models.RecordEntity, int64, apperrors.AppError) {
	filter := bson.M{"deleted_at": bson.M{"$exists": false}}

	if params.Type != "" {
		filter["type"] = params.Type
	}
	if params.Category != "" {
		filter["category"] = params.Category
	}
	if params.DateFrom != nil || params.DateTo != nil {
		dateFilter := bson.M{}
		if params.DateFrom != nil {
			dateFilter["$gte"] = *params.DateFrom
		}
		if params.DateTo != nil {
			dateFilter["$lte"] = *params.DateTo
		}
		filter["date"] = dateFilter
	}
	if params.Search != "" {
		filter["$text"] = bson.M{"$search": params.Search}
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		slog.Error("failed to count records", "error", err)
		return nil, 0, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to count records", err)
	}

	if total == 0 {
		return []*models.RecordEntity{}, 0, nil
	}

	offset := int64((params.Page - 1) * params.PerPage)

	sortField := "date"
	if params.SortBy != "" {
		sortField = params.SortBy
	}
	sortDir := -1
	if params.SortDir != 0 {
		sortDir = params.SortDir
	}

	opts := options.Find().
		SetSkip(offset).
		SetLimit(int64(params.PerPage)).
		SetSort(bson.D{{Key: sortField, Value: sortDir}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		slog.Error("failed to query records", "error", err)
		return nil, 0, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to query records", err)
	}
	defer cursor.Close(ctx)

	var records []*models.RecordEntity
	if err := cursor.All(ctx, &records); err != nil {
		slog.Error("failed to decode records", "error", err)
		return nil, 0, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to decode records", err)
	}

	return records, total, nil
}

func (r *RecordRepositoryImpl) Update(ctx context.Context, id primitive.ObjectID, updateFields map[string]interface{}) (*models.RecordEntity, apperrors.AppError) {
	filter := bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}
	update := bson.M{"$set": updateFields}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var record models.RecordEntity
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&record)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, apperrors.NotFoundErrorWithCode(apperrors.RecordNotFound)
		}
		slog.Error("failed to update record", "id", id.Hex(), "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to update record", err)
	}
	return &record, nil
}

func (r *RecordRepositoryImpl) SoftDelete(ctx context.Context, id primitive.ObjectID, deletedBy string) apperrors.AppError {
	now := time.Now().UTC()
	filter := bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}
	update := bson.M{"$set": bson.M{
		"deleted_at": now,
		"updated_at": now,
		"updated_by": deletedBy,
	}}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		slog.Error("failed to soft delete record", "id", id.Hex(), "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.DbWriteError, "Failed to delete record", err)
	}
	if result.MatchedCount == 0 {
		return apperrors.NotFoundErrorWithCode(apperrors.RecordNotFound)
	}
	return nil
}

func (r *RecordRepositoryImpl) GetSummary(ctx context.Context) (*models.DashboardSummary, apperrors.AppError) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"deleted_at": bson.M{"$exists": false}}}},
		{{Key: "$group", Value: bson.M{
			"_id": nil,
			"total_income": bson.M{"$sum": bson.M{
				"$cond": bson.A{bson.M{"$eq": bson.A{"$type", "income"}}, "$amount", 0},
			}},
			"total_expense": bson.M{"$sum": bson.M{
				"$cond": bson.A{bson.M{"$eq": bson.A{"$type", "expense"}}, "$amount", 0},
			}},
			"record_count": bson.M{"$sum": 1},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		slog.Error("failed to get dashboard summary", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to get dashboard summary", err)
	}
	defer cursor.Close(ctx)

	summary := &models.DashboardSummary{}
	if cursor.Next(ctx) {
		var result struct {
			TotalIncome  float64 `bson:"total_income"`
			TotalExpense float64 `bson:"total_expense"`
			RecordCount  int64   `bson:"record_count"`
		}
		if err := cursor.Decode(&result); err != nil {
			slog.Error("failed to decode dashboard summary", "error", err)
			return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to decode summary", err)
		}
		summary.TotalIncome = result.TotalIncome
		summary.TotalExpense = result.TotalExpense
		summary.NetBalance = result.TotalIncome - result.TotalExpense
		summary.RecordCount = result.RecordCount
	}

	return summary, nil
}

func (r *RecordRepositoryImpl) GetCategorySummary(ctx context.Context, recordType constants.RecordType) ([]*models.CategorySummary, apperrors.AppError) {
	matchFilter := bson.M{"deleted_at": bson.M{"$exists": false}}
	if recordType != "" {
		matchFilter["type"] = recordType
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: matchFilter}},
		{{Key: "$group", Value: bson.M{
			"_id":          "$category",
			"total_amount": bson.M{"$sum": "$amount"},
			"count":        bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"total_amount": -1}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		slog.Error("failed to get category summary", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to get category summary", err)
	}
	defer cursor.Close(ctx)

	var categories []*models.CategorySummary
	if err := cursor.All(ctx, &categories); err != nil {
		slog.Error("failed to decode category summary", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to decode category summary", err)
	}

	return categories, nil
}

func (r *RecordRepositoryImpl) GetMonthlyTrends(ctx context.Context, months int) ([]*models.TrendData, apperrors.AppError) {
	startDate := time.Now().UTC().AddDate(0, -months, 0)

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{
			"deleted_at": bson.M{"$exists": false},
			"date":       bson.M{"$gte": startDate},
		}}},
		{{Key: "$group", Value: bson.M{
			"_id": bson.M{
				"year":  bson.M{"$year": "$date"},
				"month": bson.M{"$month": "$date"},
			},
			"total_income": bson.M{"$sum": bson.M{
				"$cond": bson.A{bson.M{"$eq": bson.A{"$type", "income"}}, "$amount", 0},
			}},
			"total_expense": bson.M{"$sum": bson.M{
				"$cond": bson.A{bson.M{"$eq": bson.A{"$type", "expense"}}, "$amount", 0},
			}},
			"count": bson.M{"$sum": 1},
		}}},
		{{Key: "$sort", Value: bson.M{"_id.year": 1, "_id.month": 1}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		slog.Error("failed to get monthly trends", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to get monthly trends", err)
	}
	defer cursor.Close(ctx)

	var trends []*models.TrendData
	for cursor.Next(ctx) {
		var result struct {
			ID struct {
				Year  int `bson:"year"`
				Month int `bson:"month"`
			} `bson:"_id"`
			TotalIncome  float64 `bson:"total_income"`
			TotalExpense float64 `bson:"total_expense"`
			Count        int64   `bson:"count"`
		}
		if err := cursor.Decode(&result); err != nil {
			slog.Error("failed to decode trend data", "error", err)
			return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to decode trend data", err)
		}
		trends = append(trends, &models.TrendData{
			Year:         result.ID.Year,
			Month:        result.ID.Month,
			TotalIncome:  result.TotalIncome,
			TotalExpense: result.TotalExpense,
			NetBalance:   result.TotalIncome - result.TotalExpense,
			Count:        result.Count,
		})
	}

	return trends, nil
}

func (r *RecordRepositoryImpl) GetRecentRecords(ctx context.Context, limit int) ([]*models.RecordEntity, apperrors.AppError) {
	filter := bson.M{"deleted_at": bson.M{"$exists": false}}
	opts := options.Find().
		SetSort(bson.D{{Key: "date", Value: -1}}).
		SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		slog.Error("failed to get recent records", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to get recent records", err)
	}
	defer cursor.Close(ctx)

	var records []*models.RecordEntity
	if err := cursor.All(ctx, &records); err != nil {
		slog.Error("failed to decode recent records", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.DbFetchError, "Failed to decode recent records", err)
	}

	return records, nil
}
