package types

import (
	"time"

	"github.com/google/uuid"
	"github.com/skryfon/collex/internal/domain/entity"
)

// tygo:emit
// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"userName" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// tygo:emit
// LoginResponse represents a login response
type LoginResponse struct {
	AccessToken  string      `json:"accessToken"`
	RefreshToken string      `json:"refreshToken"`
	ExpiresAt    time.Time   `json:"expiresAt"`
	User         entity.User `json:"user"`
}

// tygo:emit
// RegisterRequest represents a user registration request
type RegisterRequest struct {
	FirstName   string  `json:"firstName" binding:"required"`
	LastName    string  `json:"lastName" binding:"required"`
	PhoneNumber string  `json:"phoneNumber" binding:"required"`
	Email       *string `json:"email"`
	Password    string  `json:"password" binding:"required"`
	Address     *string `json:"address"`
}

// tygo:emit
// UpdateUserRequest represents a user update request
type UpdateUserRequest struct {
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	Email     *string `json:"email"`
	Address   *string `json:"address"`
}

// tygo:emit
// ChangePasswordRequest represents a password change request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
}

// tygo:emit
// UserListResponse represents a paginated user list response
type UserListResponse struct {
	Users []entity.User `json:"users"`
	Total int           `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

// tygo:emit
// CreateRoleRequest represents a role creation request
type CreateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// tygo:emit
// UpdateRoleRequest represents a role update request
type UpdateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    *bool  `json:"isActive"`
}

// tygo:emit
// AssignRoleRequest represents a role assignment request
type AssignRoleRequest struct {
	UserID uint `json:"userId" binding:"required"`
	RoleID uint `json:"roleId" binding:"required"`
}

// tygo:emit
// CreatePermissionRequest represents a permission creation request
type CreatePermissionRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Resource    string `json:"resource" binding:"required"`
	Action      string `json:"action" binding:"required"`
}

// tygo:emit
// UpdatePermissionRequest represents a permission update request
type UpdatePermissionRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	IsActive    *bool  `json:"isActive"`
}

// tygo:emit
// RefreshTokenRequest represents a token refresh request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// tygo:emit
// RefreshTokenResponse represents a token refresh response
type RefreshTokenResponse struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

// tygo:emit
// RegisterResponse represents a user registration response
type RegisterResponse struct {
	UserID  uuid.UUID `json:"userId"`
	Message string    `json:"message"`
}

// tygo:emit
// TokenValidationResponse represents a token validation response
type TokenValidationResponse struct {
	Valid  bool        `json:"valid"`
	UserID uuid.UUID   `json:"userId"`
	Email  string      `json:"email"`
	Role   string      `json:"role"`
	Claims interface{} `json:"claims,omitempty"`
}

// tygo:emit
// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// tygo:emit
// SuccessResponse represents a success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// tygo:emit
// TokenPair represents an access and refresh token pair
type TokenPair struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
}
