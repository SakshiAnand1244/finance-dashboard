package models

// ChangePasswordRequest is the payload for POST /api/v1/auth/change-password.
// Requires the current password for verification before allowing the change.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}
