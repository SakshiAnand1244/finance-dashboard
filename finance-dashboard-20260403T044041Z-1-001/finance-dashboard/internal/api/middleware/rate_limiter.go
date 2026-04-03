package middleware

import (
	"finance-dashboard/internal/cache"
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter enforces per-user (or per-IP for unauthenticated) request limits
// using a Redis-backed sliding window counter. If the cache is unavailable,
// requests pass through (fail-open) to avoid blocking the entire service.
type RateLimiter struct {
	requests int           // max requests per window
	window   time.Duration // window duration (e.g. 1 minute)
}

// NewRateLimiter creates a rate limiter with the given thresholds.
func NewRateLimiter(requests int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		requests: requests,
		window:   window,
	}
}

// Middleware returns a Gin handler that checks and enforces the rate limit.
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		cacheProvider := cache.GetCacheProvider()
		if cacheProvider == nil {
			c.Next()
			return
		}

		key := rl.getKey(c)
		count, appErr := cacheProvider.Increment(c.Request.Context(), key, rl.window)
		if appErr != nil {
			c.Next()
			return
		}

		if count > int64(rl.requests) {
			utils.HandleErrorResponse(c, apperrors.TooManyRequestsErrorWithCode(apperrors.RateLimitExceeded))
			c.Abort()
			return
		}

		c.Next()
	}
}

// getKey builds the Redis key: "rl:<user_id>" for authenticated users, "rl:<ip>" for anonymous.
func (rl *RateLimiter) getKey(c *gin.Context) string {
	authData := GetAuthData(c)
	if authData != nil {
		return fmt.Sprintf("%s%s", constants.RATE_LIMIT_PREFIX, authData.UserID)
	}
	return fmt.Sprintf("%s%s", constants.RATE_LIMIT_PREFIX, c.ClientIP())
}
