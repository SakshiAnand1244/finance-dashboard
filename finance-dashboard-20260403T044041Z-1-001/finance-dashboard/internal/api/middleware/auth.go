// Package middleware contains all HTTP middleware for the Gin router.
// Middleware runs before handlers and handles cross-cutting concerns:
// authentication, authorization, rate limiting, timeouts, security headers, etc.
package middleware

import (
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/services"
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware extracts the JWT from the Authorization header, validates it,
// and stores the decoded claims (user_id, email, role) in the Gin context.
// Every protected route group applies this middleware.
func AuthMiddleware(authService *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader(constants.AUTHORIZATION_HEADER)
		if authHeader == "" {
			utils.HandleErrorResponse(c, apperrors.UnauthorisedErrorWithCode(apperrors.MissingAuthHeader))
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, constants.BEARER_PREFIX) {
			utils.HandleErrorResponse(c, apperrors.UnauthorisedErrorWithCode(apperrors.InvalidAuthHeader))
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, constants.BEARER_PREFIX)
		if tokenString == "" {
			utils.HandleErrorResponse(c, apperrors.UnauthorisedErrorWithCode(apperrors.InvalidAuthHeader))
			c.Abort()
			return
		}

		claims, appErr := authService.ValidateAccessToken(tokenString)
		if appErr != nil {
			utils.HandleErrorResponse(c, appErr)
			c.Abort()
			return
		}

		reqData := models.NewRequestData(claims.UserID, claims.Email, claims.Role)
		c.Set(constants.AuthDataKey(), reqData)
		c.Next()
	}
}

// GetAuthData retrieves the authenticated user's data from the Gin context.
// Returns nil if the user isn't authenticated (shouldn't happen on protected routes).
func GetAuthData(c *gin.Context) *models.RequestData {
	data, exists := c.Get(constants.AuthDataKey())
	if !exists {
		return nil
	}
	reqData, ok := data.(*models.RequestData)
	if !ok {
		return nil
	}
	return reqData
}
