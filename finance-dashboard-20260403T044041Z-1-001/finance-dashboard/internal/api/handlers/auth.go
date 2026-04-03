// Package handlers contains all HTTP handlers (controllers) for the REST API.
// Each handler struct groups related endpoints and receives its service dependency
// via constructor injection. Handlers only parse requests, validate, delegate to
// services, and format responses — no business logic lives here.
package handlers

import (
	"finance-dashboard/internal/api/middleware"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/services"
	"finance-dashboard/internal/utils"
	apperrors "finance-dashboard/internal/utils/errors"
	"finance-dashboard/internal/utils/validator"

	"github.com/gin-gonic/gin"
)

// AuthHandler groups all authentication-related endpoints.
type AuthHandler struct {
	authService *services.AuthService
}

// NewAuthHandler creates an auth handler wired to the auth service.
func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register handles POST /api/v1/auth/register — creates a new viewer account.
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authResponse, appErr := h.authService.Register(c.Request.Context(), &req)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.Created(c, "User registered successfully", authResponse)
}

// Login handles POST /api/v1/auth/login — returns access + refresh tokens.
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authResponse, appErr := h.authService.Login(c.Request.Context(), &req)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Login successful", authResponse)
}

// RefreshToken handles POST /api/v1/auth/refresh — exchanges refresh token for new pair.
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req models.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authResponse, appErr := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Token refreshed successfully", authResponse)
}

// Logout handles POST /api/v1/auth/logout — invalidates the refresh token.
func (h *AuthHandler) Logout(c *gin.Context) {
	var req models.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if appErr := h.authService.Logout(c.Request.Context(), req.RefreshToken); appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Logged out successfully", nil)
}

// ChangePassword handles POST /api/v1/auth/change-password — requires auth.
// Verifies old password, enforces strength on new one, revokes all sessions.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.InvalidRequestBody, err))
		return
	}

	if err := validator.Validate(&req); err != nil {
		utils.HandleErrorResponse(c, apperrors.ValidationErrorWithCodeErr(apperrors.FieldValidationFailed, err))
		return
	}

	authData := middleware.GetAuthData(c)
	if authData == nil {
		utils.HandleErrorResponse(c, apperrors.UnauthorisedErrorWithCode(apperrors.MissingAuthHeader))
		return
	}

	if appErr := h.authService.ChangePassword(c.Request.Context(), authData.UserID, req.OldPassword, req.NewPassword); appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Password changed successfully. Please login again.", nil)
}
