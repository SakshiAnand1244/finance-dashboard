// Package models defines all data structures used across the application.
// Each domain (user, record, token) follows a strict hierarchy:
//
//	Entity (DB row) → Domain Model → Response DTO
//
// with separate Request DTOs for input and Internal Command objects for service-layer logic.
package models

import (
	"finance-dashboard/internal/utils/constants"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ===== Entity (MongoDB document) =====

// UserEntity maps directly to a document in the "users" MongoDB collection.
// It includes the password hash which should NEVER leak outside the repository layer.
type UserEntity struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Email        string             `bson:"email"`
	PasswordHash string             `bson:"password_hash"`
	FirstName    string             `bson:"first_name"`
	LastName     string             `bson:"last_name"`
	Role         constants.Role     `bson:"role"`
	Status       constants.Status   `bson:"status"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
	CreatedBy    string             `bson:"created_by"`
	UpdatedBy    string             `bson:"updated_by"`
	DeletedAt    *time.Time         `bson:"deleted_at,omitempty"`
}

// ===== Domain Model =====

// User is the clean domain model passed between service and handler layers.
// Notice it intentionally omits PasswordHash — that stays in the repo layer.
type User struct {
	ID        primitive.ObjectID
	Email     string
	FirstName string
	LastName  string
	Role      constants.Role
	Status    constants.Status
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy string
	UpdatedBy string
	DeletedAt *time.Time
}

// ===== Converters =====

// ToUser strips sensitive fields (password hash) and converts the DB entity
// into a domain model safe to pass around the application.
func (e *UserEntity) ToUser() *User {
	return &User{
		ID:        e.ID,
		Email:     e.Email,
		FirstName: e.FirstName,
		LastName:  e.LastName,
		Role:      e.Role,
		Status:    e.Status,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		CreatedBy: e.CreatedBy,
		UpdatedBy: e.UpdatedBy,
		DeletedAt: e.DeletedAt,
	}
}

// ToUserResponse maps the domain model to the JSON response sent to the client.
func (u *User) ToUserResponse() *UserResponse {
	return &UserResponse{
		ID:        u.ID.Hex(),
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Role:      u.Role,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// ToUserEntity converts an internal create command into a MongoDB-ready document.
// It auto-generates the ObjectID and sets timestamps to now (UTC).
func (c *CreateUser) ToUserEntity() *UserEntity {
	now := time.Now().UTC()
	return &UserEntity{
		ID:           primitive.NewObjectID(),
		Email:        c.Email,
		PasswordHash: c.PasswordHash,
		FirstName:    c.FirstName,
		LastName:     c.LastName,
		Role:         c.Role,
		Status:       constants.StatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    c.CreatedBy,
		UpdatedBy:    c.CreatedBy,
	}
}

// ===== Request DTOs =====

// RegisterUserRequest is what a new user sends to POST /api/v1/auth/register.
type RegisterUserRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	FirstName string `json:"first_name" validate:"required,min=1,max=100"`
	LastName  string `json:"last_name" validate:"required,min=1,max=100"`
}

// LoginRequest is the payload for POST /api/v1/auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// RefreshTokenRequest is used for both token refresh and logout endpoints.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// CreateUserRequest is what an admin sends to POST /api/v1/users to create a user with a specific role.
type CreateUserRequest struct {
	Email     string         `json:"email" validate:"required,email"`
	Password  string         `json:"password" validate:"required,min=8"`
	FirstName string         `json:"first_name" validate:"required,min=1,max=100"`
	LastName  string         `json:"last_name" validate:"required,min=1,max=100"`
	Role      constants.Role `json:"role" validate:"required,user_role"`
}

// UpdateUserRequest allows partial updates — only non-nil fields get applied.
type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty" validate:"omitempty,min=1,max=100"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,min=1,max=100"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email"`
}

// UpdateUserStatusRequest is for PATCH /api/v1/users/:id/status (admin only).
type UpdateUserStatusRequest struct {
	Status constants.Status `json:"status" validate:"required,user_status"`
}

// UpdateUserRoleRequest is for PATCH /api/v1/users/:id/role (admin only).
type UpdateUserRoleRequest struct {
	Role constants.Role `json:"role" validate:"required,user_role"`
}

// ===== Internal Command Objects =====

// CreateUser is the internal representation after the handler has validated input
// and hashed the password. It bridges request DTO → entity conversion.
type CreateUser struct {
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	Role         constants.Role
	CreatedBy    string
}

// UpdateUser carries the fields to be updated. Nil pointer = skip that field.
type UpdateUser struct {
	UserID    string
	FirstName *string
	LastName  *string
	Email     *string
	UpdatedBy string
}

// ===== Response DTOs =====

// UserResponse is the JSON shape returned to the client for user data.
// Sensitive fields like password hash are never included.
type UserResponse struct {
	ID        string           `json:"id"`
	Email     string           `json:"email"`
	FirstName string           `json:"first_name"`
	LastName  string           `json:"last_name"`
	Role      constants.Role   `json:"role"`
	Status    constants.Status `json:"status"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

// AuthResponse is returned on register, login, and token refresh.
// It includes both tokens and the user profile in one response.
type AuthResponse struct {
	AccessToken  string        `json:"access_token"`
	RefreshToken string        `json:"refresh_token"`
	ExpiresIn    int64         `json:"expires_in"`
	TokenType    string        `json:"token_type"`
	User         *UserResponse `json:"user"`
}

// ===== Fetch/Filter Params =====

// FetchUsersRequest captures query parameters for GET /api/v1/users.
type FetchUsersRequest struct {
	Page    int              `form:"page"`
	PerPage int              `form:"per_page"`
	Status  constants.Status `form:"status"`
	Role    constants.Role   `form:"role"`
	Search  string           `form:"search"`
}

// InternalFetchUsers is the service-layer version of FetchUsersRequest.
type InternalFetchUsers struct {
	Page    int
	PerPage int
	Status  constants.Status
	Role    constants.Role
	Search  string
}

// ToInternal converts the handler-level request to the service-layer params.
func (f *FetchUsersRequest) ToInternal() *InternalFetchUsers {
	return &InternalFetchUsers{
		Page:    f.Page,
		PerPage: f.PerPage,
		Status:  f.Status,
		Role:    f.Role,
		Search:  f.Search,
	}
}
