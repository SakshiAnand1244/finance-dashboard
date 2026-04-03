package main

import (
	"context"
	"finance-dashboard/internal/api"
	"finance-dashboard/internal/cache"
	"finance-dashboard/internal/config"
	"finance-dashboard/internal/utils/logger"
	"finance-dashboard/pkg/database"
	pkgRedis "finance-dashboard/pkg/redis"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Auto-load .env file (ignore error if file doesn't exist — e.g. in Docker where env is injected)
	_ = godotenv.Load()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.InitLogger(cfg.Environment)

	slog.Info("starting finance dashboard service",
		"environment", cfg.Environment,
		"port", cfg.ServerPort,
	)

	// Connect to MongoDB
	dbConfig := &database.Config{
		URI:            cfg.MongoURI,
		Database:       cfg.MongoDBName,
		ConnectTimeout: 10 * time.Second,
		MaxPoolSize:    100,
		MinPoolSize:    10,
	}

	db, err := database.Connect(dbConfig)
	if err != nil {
		slog.Error("failed to connect to MongoDB", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("failed to close MongoDB connection", "error", err)
		}
	}()

	slog.Info("connected to MongoDB successfully")

	// Setup MongoDB indexes
	if err := setupIndexes(db); err != nil {
		slog.Error("failed to setup MongoDB indexes", "error", err)
		os.Exit(1)
	}

	// Connect to Redis
	redisConfig := &pkgRedis.Config{
		Address:  cfg.RedisAddress,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}

	redisClient, err := pkgRedis.Connect(redisConfig)
	if err != nil {
		slog.Error("failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			slog.Error("failed to close Redis connection", "error", err)
		}
	}()

	slog.Info("connected to Redis successfully")

	// Initialize cache provider
	cache.InitCacheProvider(redisClient)
	slog.Info("cache provider initialized")

	// Seed admin user if configured
	seedAdminUser(db)

	// Validate JWT secret in production
	if cfg.Environment == "production" && cfg.JWTSecret == "change-me-in-production" {
		slog.Error("FATAL: JWT_SECRET must be changed in production")
		os.Exit(1)
	}

	// Initialize API server
	server := api.NewServer(cfg, db, redisClient)

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      server.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start HTTP server in a goroutine
	go func() {
		slog.Info("HTTP server starting", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
	}

	slog.Info("server exited")
}
