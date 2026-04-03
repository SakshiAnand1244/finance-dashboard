package main

import (
	"context"
	"finance-dashboard/internal/utils/constants"
	"finance-dashboard/pkg/database"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func setupIndexes(db *database.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Users collection indexes
	usersCollection := db.Collection(constants.COLLECTION_USERS)
	userIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "role", Value: 1}},
		},
	}

	if _, err := usersCollection.Indexes().CreateMany(ctx, userIndexes); err != nil {
		slog.Error("failed to create user indexes", "error", err)
		return err
	}
	slog.Info("user indexes created successfully")

	// Records collection indexes
	recordsCollection := db.Collection(constants.COLLECTION_RECORDS)
	recordIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "type", Value: 1},
				{Key: "category", Value: 1},
				{Key: "date", Value: -1},
			},
		},
		{
			Keys: bson.D{{Key: "date", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "created_by", Value: 1}},
		},
		{
			Keys:    bson.D{{Key: "category", Value: "text"}, {Key: "description", Value: "text"}},
			Options: options.Index().SetName("records_text_search"),
		},
	}

	if _, err := recordsCollection.Indexes().CreateMany(ctx, recordIndexes); err != nil {
		slog.Error("failed to create record indexes", "error", err)
		return err
	}
	slog.Info("record indexes created successfully")

	// Refresh tokens collection indexes
	tokensCollection := db.Collection(constants.COLLECTION_REFRESH_TOKENS)
	tokenIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "token", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		},
		{
			Keys:    bson.D{{Key: "expires_at", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(0),
		},
	}

	if _, err := tokensCollection.Indexes().CreateMany(ctx, tokenIndexes); err != nil {
		slog.Error("failed to create token indexes", "error", err)
		return err
	}
	slog.Info("token indexes created successfully")

	return nil
}
