// Package database provides a thin wrapper around the official MongoDB driver.
// It handles connection pooling, health checks, and exposes a Collection()
// helper so repositories never touch the raw driver directly.
package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Config holds MongoDB connection parameters.
type Config struct {
	URI            string        // e.g. "mongodb://localhost:27017"
	Database       string        // database name to use
	ConnectTimeout time.Duration // max time to wait for initial connection
	MaxPoolSize    uint64        // upper bound on connection pool
	MinPoolSize    uint64        // keep at least this many idle connections
}

// DefaultConfig returns safe defaults for local development.
func DefaultConfig() *Config {
	return &Config{
		URI:            "mongodb://localhost:27017",
		Database:       "finance_dashboard",
		ConnectTimeout: 10 * time.Second,
		MaxPoolSize:    100,
		MinPoolSize:    10,
	}
}

// DB wraps the MongoDB client and database handle.
// All repository implementations receive this and call db.Collection(name) to get
// a collection handle — they never create their own connections.
type DB struct {
	client   *mongo.Client
	database *mongo.Database
	config   *Config
}

// Connect establishes a connection to MongoDB, pings it to verify,
// and returns a ready-to-use DB instance. Fails fast if unreachable.
func Connect(cfg *Config) (*DB, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	opts := options.Client().
		ApplyURI(cfg.URI).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetMinPoolSize(cfg.MinPoolSize)

	client, err := mongo.Connect(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	return &DB{
		client:   client,
		database: client.Database(cfg.Database),
		config:   cfg,
	}, nil
}

// Close gracefully disconnects from MongoDB. Called in main.go's defer block.
func (db *DB) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return db.client.Disconnect(ctx)
}

// Ping checks if MongoDB is reachable. Used by health check endpoints.
func (db *DB) Ping(ctx context.Context) error {
	return db.client.Ping(ctx, readpref.Primary())
}

// IsHealthy is a convenience wrapper — returns true if Ping succeeds.
func (db *DB) IsHealthy(ctx context.Context) bool {
	return db.Ping(ctx) == nil
}

// Collection returns a handle to the named collection in the configured database.
func (db *DB) Collection(name string) *mongo.Collection {
	return db.database.Collection(name)
}

// Client exposes the underlying mongo.Client (rarely needed outside this package).
func (db *DB) Client() *mongo.Client {
	return db.client
}

// Database exposes the underlying mongo.Database handle.
func (db *DB) Database() *mongo.Database {
	return db.database
}
