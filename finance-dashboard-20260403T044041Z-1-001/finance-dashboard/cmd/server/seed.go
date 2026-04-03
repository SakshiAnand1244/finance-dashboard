package main

import (
	"context"
	"finance-dashboard/internal/utils/constants"
	"finance-dashboard/pkg/database"
	"finance-dashboard/pkg/utility"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func seedAdminUser(db *database.DB) {
	adminEmail := utility.GetEnv("ADMIN_EMAIL", "")
	adminPassword := utility.GetEnv("ADMIN_PASSWORD", "")

	if adminEmail == "" || adminPassword == "" {
		slog.Info("ADMIN_EMAIL or ADMIN_PASSWORD not set, skipping admin seed")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := db.Collection(constants.COLLECTION_USERS)

	var existing bson.M
	err := collection.FindOne(ctx, bson.M{"email": adminEmail}).Decode(&existing)
	if err == nil {
		slog.Info("admin user already exists, skipping seed", "email", adminEmail)
		return
	}
	if err != mongo.ErrNoDocuments {
		slog.Error("failed to check for existing admin", "error", err)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to hash admin password", "error", err)
		return
	}

	now := time.Now().UTC()
	adminUser := bson.M{
		"_id":           primitive.NewObjectID(),
		"email":         adminEmail,
		"password_hash": string(hashedPassword),
		"first_name":    "Admin",
		"last_name":     "User",
		"role":          constants.RoleAdmin,
		"status":        constants.StatusActive,
		"created_at":    now,
		"updated_at":    now,
		"created_by":    "system",
		"updated_by":    "system",
	}

	if _, err := collection.InsertOne(ctx, adminUser); err != nil {
		slog.Error("failed to seed admin user", "error", err)
		return
	}

	slog.Info("admin user seeded successfully", "email", adminEmail)
}
