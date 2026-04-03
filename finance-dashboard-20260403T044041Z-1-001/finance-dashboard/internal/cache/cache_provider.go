// Package cache provides a generic caching interface backed by Redis.
// The CacheProvider is initialized once at startup (in main.go) and accessed
// via GetCacheProvider() throughout the application — rate limiter, dashboard
// service, and anywhere else that needs fast key-value operations.
package cache

import (
	"context"
	apperrors "finance-dashboard/internal/utils/errors"
	pkgRedis "finance-dashboard/pkg/redis"
	"time"
)

var cacheProvider CacheProvider

// CacheProvider defines the contract for all cache operations.
// Using an interface lets us swap Redis for an in-memory store in tests.
type CacheProvider interface {
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) apperrors.AppError
	Get(ctx context.Context, key string) (string, apperrors.AppError)
	Delete(ctx context.Context, keys ...string) apperrors.AppError
	Increment(ctx context.Context, key string, ttl time.Duration) (int64, apperrors.AppError)
}

// InitCacheProvider creates the Redis-backed cache singleton. Called once in main.go.
func InitCacheProvider(redisClient *pkgRedis.Client) {
	cacheProvider = newRedisCacheProvider(redisClient)
}

// GetCacheProvider returns the singleton. Returns nil if not initialized yet.
func GetCacheProvider() CacheProvider {
	return cacheProvider
}
