package middleware

import (
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"

	"github.com/gin-gonic/gin"
)

// RequireRole rejects the request with 403 if the user's role is not in the allowed list.
// Example: RequireRole(constants.RoleAdmin, constants.RoleAnalyst) allows admin and analyst.
func RequireRole(allowedRoles ...constants.Role) gin.HandlerFunc {
	roleSet := make(map[constants.Role]struct{}, len(allowedRoles))
	for _, r := range allowedRoles {
		roleSet[r] = struct{}{}
	}

	return func(c *gin.Context) {
		authData := GetAuthData(c)
		if authData == nil {
			utils.HandleErrorResponse(c, apperrors.UnauthorisedErrorWithCode(apperrors.MissingAuthHeader))
			c.Abort()
			return
		}

		if _, allowed := roleSet[authData.Role]; !allowed {
			utils.HandleErrorResponse(c, apperrors.ForbiddenErrorWithCodeMsg(apperrors.InsufficientRole, "You do not have permission to perform this action"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAdminOrSelf lets admins access any user's resource, but non-admins can only
// access their own (by comparing the :id path param with their JWT user_id).
// Used on GET/PUT /api/v1/users/:id so viewers can see their own profile.
func RequireAdminOrSelf() gin.HandlerFunc {
	return func(c *gin.Context) {
		authData := GetAuthData(c)
		if authData == nil {
			utils.HandleErrorResponse(c, apperrors.UnauthorisedErrorWithCode(apperrors.MissingAuthHeader))
			c.Abort()
			return
		}

		if authData.Role == constants.RoleAdmin {
			c.Next()
			return
		}

		pathUserID := c.Param("id")
		if pathUserID != "" && pathUserID == authData.UserID {
			c.Next()
			return
		}

		utils.HandleErrorResponse(c, apperrors.ForbiddenErrorWithCodeMsg(apperrors.PermissionDenied, "You can only access your own resource"))
		c.Abort()
	}
}
