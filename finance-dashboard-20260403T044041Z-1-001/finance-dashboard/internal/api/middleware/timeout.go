package middleware

import (
	"context"
	"finance-dashboard/pkg/utility"
	"time"

	"github.com/gin-gonic/gin"
)

func TimeoutMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		timeout := utility.GetEnvDuration("API_TIMEOUT", time.Minute)
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
