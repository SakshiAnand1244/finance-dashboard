// Package services contains all business logic for the application.
// Services sit between handlers (HTTP layer) and repositories (data layer).
// They never touch gin.Context or MongoDB directly — that's by design.
package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"finance-dashboard/internal/config"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/repositories"
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles everything auth-related: registration, login, JWT generation,
// token refresh, logout, password changes, and token revocation.
// It's the only service that touches password hashes and JWT signing.
type AuthService struct {
	userRepo  repositories.UserRepository
	tokenRepo repositories.TokenRepository
	config    *config.Config
}

// NewAuthService wires up the auth service with its dependencies.
func NewAuthService(userRepo repositories.UserRepository, tokenRepo repositories.TokenRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		config:    cfg,
	}
}

// Register creates a new user account and returns access + refresh tokens.
// New users always get the "viewer" role — only admins can promote them.
// Password strength is enforced here (uppercase, lowercase, digit, special char).
func (s *AuthService) Register(ctx context.Context, req *models.RegisterUserRequest) (*models.AuthResponse, apperrors.AppError) {
	// Normalize email
	normalizedEmail := utils.NormalizeEmail(req.Email)

	// Check if user already exists
	existing, _ := s.userRepo.GetByEmail(ctx, normalizedEmail)
	if existing != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.UserEmailExists, "User with this email already exists")
	}

	// Validate password strength
	if msg := utils.ValidatePasswordStrength(req.Password); msg != "" {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.FieldValidationFailed, msg)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.PasswordHashFailed, "Failed to hash password", err)
	}

	// Create user entity
	createUser := &models.CreateUser{
		Email:        normalizedEmail,
		PasswordHash: string(hashedPassword),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         constants.RoleViewer,
		CreatedBy:    "self",
	}

	userEntity := createUser.ToUserEntity()
	if appErr := s.userRepo.Create(ctx, userEntity); appErr != nil {
		return nil, appErr
	}

	// Generate tokens
	user := userEntity.ToUser()
	return s.generateAuthResponse(ctx, user)
}

// Login verifies email + password and returns fresh tokens.
// Inactive users are rejected even if their password is correct.
func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest) (*models.AuthResponse, apperrors.AppError) {
	normalizedEmail := utils.NormalizeEmail(req.Email)
	userEntity, appErr := s.userRepo.GetByEmail(ctx, normalizedEmail)
	if appErr != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidCredentials, "Invalid email or password")
	}

	if userEntity.Status != constants.StatusActive {
		return nil, apperrors.ForbiddenErrorWithCodeMsg(apperrors.UserInactive, "User account is inactive")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(userEntity.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidCredentials, "Invalid email or password")
	}

	user := userEntity.ToUser()
	return s.generateAuthResponse(ctx, user)
}

// RefreshToken exchanges a valid refresh token for a new access + refresh token pair.
// The old refresh token is always deleted (rotation) to prevent reuse.
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*models.AuthResponse, apperrors.AppError) {
	// Validate refresh token exists in DB
	tokenEntity, appErr := s.tokenRepo.GetByToken(ctx, refreshToken)
	if appErr != nil {
		return nil, apperrors.UnauthorisedErrorWithCodeMsg(apperrors.RefreshTokenNotFound, "Invalid or expired refresh token")
	}

	// Check if expired
	if time.Now().UTC().After(tokenEntity.ExpiresAt) {
		_ = s.tokenRepo.DeleteByToken(ctx, refreshToken)
		return nil, apperrors.UnauthorisedErrorWithCodeMsg(apperrors.RefreshTokenExpired, "Refresh token has expired")
	}

	// Get user
	userEntity, appErr := s.userRepo.GetByID(ctx, tokenEntity.UserID)
	if appErr != nil {
		return nil, appErr
	}

	if userEntity.Status != constants.StatusActive {
		return nil, apperrors.ForbiddenErrorWithCodeMsg(apperrors.UserInactive, "User account is inactive")
	}

	// Delete old refresh token
	_ = s.tokenRepo.DeleteByToken(ctx, refreshToken)

	// Generate new tokens
	user := userEntity.ToUser()
	return s.generateAuthResponse(ctx, user)
}

// Logout invalidates the given refresh token so it can't be used again.
func (s *AuthService) Logout(ctx context.Context, refreshToken string) apperrors.AppError {
	return s.tokenRepo.DeleteByToken(ctx, refreshToken)
}

// ChangePassword verifies the old password, enforces strength rules on the new one,
// updates the hash in the DB, then revokes ALL refresh tokens for this user.
// This forces every device to re-login with the new password.
func (s *AuthService) ChangePassword(ctx context.Context, userID string, oldPassword, newPassword string) apperrors.AppError {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid user ID format")
	}

	userEntity, appErr := s.userRepo.GetByID(ctx, objectID)
	if appErr != nil {
		return appErr
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userEntity.PasswordHash), []byte(oldPassword)); err != nil {
		return apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidCredentials, "Current password is incorrect")
	}

	if msg := utils.ValidatePasswordStrength(newPassword); msg != "" {
		return apperrors.ValidationErrorWithCodeMsg(apperrors.FieldValidationFailed, msg)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to hash new password", "error", err)
		return apperrors.InternalErrorWithCodeMsgErr(apperrors.PasswordHashFailed, "Failed to hash password", err)
	}

	updateFields := map[string]interface{}{
		"password_hash": string(hashedPassword),
		"updated_at":    time.Now().UTC(),
		"updated_by":    userID,
	}

	if _, appErr := s.userRepo.Update(ctx, objectID, updateFields); appErr != nil {
		return appErr
	}

	// Revoke all refresh tokens for this user (force re-login)
	_ = s.tokenRepo.DeleteAllByUserID(ctx, objectID)

	return nil
}

// RevokeAllUserTokens deletes every refresh token for a user.
// Called when an admin changes a user's role or status, so the user
// is forced to re-login and get a new JWT with updated claims.
func (s *AuthService) RevokeAllUserTokens(ctx context.Context, userID string) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return
	}
	if delErr := s.tokenRepo.DeleteAllByUserID(ctx, objectID); delErr != nil {
		slog.Warn("failed to revoke tokens for user", "user_id", userID, "error", delErr.Error())
	}
}

// generateAuthResponse creates a JWT access token + random refresh token,
// stores the refresh token in MongoDB, and returns the full auth response.
func (s *AuthService) generateAuthResponse(ctx context.Context, user *models.User) (*models.AuthResponse, apperrors.AppError) {
	// Generate access token (JWT)
	accessToken, err := s.generateAccessToken(user)
	if err != nil {
		slog.Error("failed to generate access token", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.TokenGenerationFailed, "Failed to generate access token", err)
	}

	// Generate refresh token (random string stored in DB)
	refreshToken, err := generateRandomToken()
	if err != nil {
		slog.Error("failed to generate refresh token", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.TokenGenerationFailed, "Failed to generate refresh token", err)
	}

	// Store refresh token
	now := time.Now().UTC()
	tokenEntity := &models.RefreshTokenEntity{
		ID:        primitive.NewObjectID(),
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: now.Add(s.config.RefreshTokenExpiry),
		CreatedAt: now,
	}

	if appErr := s.tokenRepo.Create(ctx, tokenEntity); appErr != nil {
		return nil, appErr
	}

	return &models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.AccessTokenExpiry.Seconds()),
		TokenType:    "Bearer",
		User:         user.ToUserResponse(),
	}, nil
}

// generateAccessToken builds a signed JWT with user_id, email, and role claims.
func (s *AuthService) generateAccessToken(user *models.User) (string, error) {
	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"user_id": user.ID.Hex(),
		"email":   user.Email,
		"role":    user.Role,
		"iat":     now.Unix(),
		"exp":     now.Add(s.config.AccessTokenExpiry).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.JWTSecret))
}

// ValidateAccessToken parses and verifies a JWT, returning the embedded claims.
// Used by the auth middleware on every protected request.
func (s *AuthService) ValidateAccessToken(tokenString string) (*models.JWTClaims, apperrors.AppError) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.config.JWTSecret), nil
	})

	if err != nil {
		return nil, apperrors.UnauthorisedErrorWithCodeMsgErr(apperrors.TokenInvalid, "Invalid or expired token", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, apperrors.UnauthorisedErrorWithCodeMsg(apperrors.TokenInvalid, "Invalid token claims")
	}

	userID, _ := claims["user_id"].(string)
	email, _ := claims["email"].(string)
	role, _ := claims["role"].(string)

	return &models.JWTClaims{
		UserID: userID,
		Email:  email,
		Role:   constants.Role(role),
	}, nil
}

// generateRandomToken creates a cryptographically secure 64-character hex string
// used as refresh tokens. Stored in MongoDB, not in the JWT.
func generateRandomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
