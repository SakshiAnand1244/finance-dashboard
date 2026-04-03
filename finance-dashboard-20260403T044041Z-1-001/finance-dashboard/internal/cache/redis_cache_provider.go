package cache

import (
	"context"
	"encoding/json"
	apperrors "finance-dashboard/internal/utils/errors"
	pkgRedis "finance-dashboard/pkg/redis"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

// redisCacheProvider implements CacheProvider using Redis as the backing store.
// Values are JSON-serialized before storing, so any struct can be cached.
type redisCacheProvider struct {
	client *pkgRedis.Client
}

func newRedisCacheProvider(redisClient *pkgRedis.Client) *redisCacheProvider {
	return &redisCacheProvider{client: redisClient}
}

// Set serializes the value to JSON and stores it in Redis with the given TTL.
func (r *redisCacheProvider) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) apperrors.AppError {
	data, err := json.Marshal(value)
	if err != nil {
		slog.Error("failed to marshal cache value", "key", key, "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.UnexpectedError, "Failed to marshal cache value", err)
	}

	if err := r.client.Set(ctx, key, data, ttl).Err(); err != nil {
		slog.Error("failed to set cache", "key", key, "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.UnexpectedError, "Failed to set cache", err)
	}
	return nil
}

// Get retrieves a cached value by key. Returns empty string on cache miss (not an error).
func (r *redisCacheProvider) Get(ctx context.Context, key string) (string, apperrors.AppError) {
	val, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil
		}
		slog.Error("failed to get cache", "key", key, "error", err)
		return "", apperrors.InternalErrorWithCodeMsgErr(apperrors.UnexpectedError, "Failed to get cache", err)
	}
	return val, nil
}

// Delete removes one or more keys from the cache. Used for cache invalidation.
func (r *redisCacheProvider) Delete(ctx context.Context, keys ...string) apperrors.AppError {
	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		slog.Error("failed to delete cache", "keys", keys, "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.UnexpectedError, "Failed to delete cache", err)
	}
	return nil
}

// Increment atomically increments a counter and sets TTL on first increment.
// Used by the rate limiter to count requests per window.
func (r *redisCacheProvider) Increment(ctx context.Context, key string, ttl time.Duration) (int64, apperrors.AppError) {
	count, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		slog.Error("failed to increment cache", "key", key, "error", err)
		return 0, apperrors.InternalErrorWithCodeMsgErr(apperrors.UnexpectedError, "Failed to increment cache", err)
	}

	if count == 1 && ttl > 0 {
		_ = r.client.Expire(ctx, key, ttl).Err()
	}

	return count, nil
}
