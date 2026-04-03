// Package redis wraps the go-redis client with a simple Connect / IsHealthy API.
// It's used by the cache layer for key-value caching and by the rate limiter
// for sliding-window counters.
package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config holds Redis connection settings.
type Config struct {
	Address  string // host:port
	Password string // empty for no auth
	DB       int    // database index (0-15)
}

// Client embeds the go-redis client so callers can use all native methods
// while we add our own helpers (like IsHealthy) on top.
type Client struct {
	*redis.Client
}

// Connect creates a new Redis client and verifies the connection with a ping.
func Connect(cfg *Config) (*Client, error) {
	if cfg == nil {
		cfg = &Config{Address: "localhost:6379", DB: 0}
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Client{Client: client}, nil
}

func (c *Client) IsHealthy(ctx context.Context) bool {
	return c.Ping(ctx).Err() == nil
}
