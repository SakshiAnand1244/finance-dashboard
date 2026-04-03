package services

import (
	"context"
	"finance-dashboard/internal/models"
	"finance-dashboard/internal/repositories"
	"finance-dashboard/internal/utils"
	"finance-dashboard/internal/utils/constants"
	apperrors "finance-dashboard/internal/utils/errors"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// UserService handles all user management: CRUD, status changes, role assignments.
// When a user's status or role changes, it calls AuthService to revoke their tokens
// so they're forced to re-login with updated permissions.
type UserService struct {
	userRepo    repositories.UserRepository
	authService *AuthService
}

// NewUserService wires up dependencies. The authService reference is needed
// for token revocation when status/role changes.
func NewUserService(userRepo repositories.UserRepository, authService *AuthService) *UserService {
	return &UserService{userRepo: userRepo, authService: authService}
}

// CreateUser is the admin-only flow for creating users with a specific role.
// Emails are normalized to lowercase and password strength is enforced.
func (s *UserService) CreateUser(ctx context.Context, req *models.CreateUserRequest, createdBy string) (*models.User, apperrors.AppError) {
	// Check if email already exists
	normalizedEmail := utils.NormalizeEmail(req.Email)
	existing, _ := s.userRepo.GetByEmail(ctx, normalizedEmail)
	if existing != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.UserEmailExists, "User with this email already exists")
	}

	if msg := utils.ValidatePasswordStrength(req.Password); msg != "" {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.FieldValidationFailed, msg)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		return nil, apperrors.InternalErrorWithCodeMsgErr(apperrors.PasswordHashFailed, "Failed to hash password", err)
	}

	createUser := &models.CreateUser{
		Email:        normalizedEmail,
		PasswordHash: string(hashedPassword),
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         req.Role,
		CreatedBy:    createdBy,
	}

	userEntity := createUser.ToUserEntity()
	if appErr := s.userRepo.Create(ctx, userEntity); appErr != nil {
		return nil, appErr
	}

	user := userEntity.ToUser()
	return user, nil
}

// GetUserByID fetches a single user by their MongoDB ObjectID (hex string).
func (s *UserService) GetUserByID(ctx context.Context, id string) (*models.User, apperrors.AppError) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid user ID format")
	}

	userEntity, appErr := s.userRepo.GetByID(ctx, objectID)
	if appErr != nil {
		return nil, appErr
	}

	return userEntity.ToUser(), nil
}

// GetUsers returns a paginated, filterable list of users.
func (s *UserService) GetUsers(ctx context.Context, params *models.InternalFetchUsers) ([]*models.User, int64, apperrors.AppError) {
	entities, total, appErr := s.userRepo.GetAll(ctx, params)
	if appErr != nil {
		return nil, 0, appErr
	}

	users := make([]*models.User, len(entities))
	for i, entity := range entities {
		users[i] = entity.ToUser()
	}
	return users, total, nil
}

// UpdateUser applies partial updates (only non-nil fields) to a user profile.
// Checks for email uniqueness if the email is being changed.
func (s *UserService) UpdateUser(ctx context.Context, req *models.UpdateUser) (*models.User, apperrors.AppError) {
	objectID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid user ID format")
	}

	// Verify user exists
	_, appErr := s.userRepo.GetByID(ctx, objectID)
	if appErr != nil {
		return nil, appErr
	}

	updateFields := map[string]interface{}{
		"updated_at": time.Now().UTC(),
		"updated_by": req.UpdatedBy,
	}

	if req.FirstName != nil {
		updateFields["first_name"] = *req.FirstName
	}
	if req.LastName != nil {
		updateFields["last_name"] = *req.LastName
	}
	if req.Email != nil {
		// Check for duplicate email
		existing, _ := s.userRepo.GetByEmail(ctx, *req.Email)
		if existing != nil && existing.ID != objectID {
			return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.UserEmailExists, "User with this email already exists")
		}
		updateFields["email"] = *req.Email
	}

	updatedEntity, appErr := s.userRepo.Update(ctx, objectID, updateFields)
	if appErr != nil {
		return nil, appErr
	}

	return updatedEntity.ToUser(), nil
}

// UpdateUserStatus activates or deactivates a user (admin only).
// After changing status, all refresh tokens are revoked so the user
// can't continue using an old session.
func (s *UserService) UpdateUserStatus(ctx context.Context, userID string, status constants.Status, updatedBy string) (*models.User, apperrors.AppError) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid user ID format")
	}

	userEntity, appErr := s.userRepo.UpdateStatus(ctx, objectID, status, updatedBy)
	if appErr != nil {
		return nil, appErr
	}

	// Revoke all tokens when user status changes (force re-login with new status)
	s.authService.RevokeAllUserTokens(ctx, userID)

	return userEntity.ToUser(), nil
}

// UpdateUserRole changes a user's role (admin only).
// Revokes all tokens so the next JWT the user gets will have the updated role.
func (s *UserService) UpdateUserRole(ctx context.Context, userID string, role constants.Role, updatedBy string) (*models.User, apperrors.AppError) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, apperrors.ValidationErrorWithCodeMsg(apperrors.InvalidPathParam, "Invalid user ID format")
	}

	userEntity, appErr := s.userRepo.UpdateRole(ctx, objectID, role, updatedBy)
	if appErr != nil {
		return nil, appErr
	}

	// Revoke all tokens when user role changes (force re-login with new role in JWT)
	s.authService.RevokeAllUserTokens(ctx, userID)

	return userEntity.ToUser(), nil
}
