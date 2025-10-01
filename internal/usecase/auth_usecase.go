package usecase

import (
	"context"
	"log"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/skryfon/collex/internal/domain/entity"
	domainErrors "github.com/skryfon/collex/internal/domain/errors"
	"github.com/skryfon/collex/internal/domain/repository"
	"github.com/skryfon/collex/internal/domain/service"
	"github.com/skryfon/collex/internal/types"
)

// AuthUseCase defines the interface for authentication use cases
type AuthUseCase interface {
}

// authUseCase implements AuthUseCase interface
type authUseCase struct {
	userRepo     repository.UserRepository
	auditRepo    repository.AuditLogRepository
	securityRepo repository.SecurityEventRepository
	tokenService service.TokenService
	authService  service.AuthService
}

// NewAuthUseCase creates a new authentication use case
func NewAuthUseCase(
	userRepo repository.UserRepository,
	auditRepo repository.AuditLogRepository,
	securityRepo repository.SecurityEventRepository,
	tokenService service.TokenService,
	authService service.AuthService,
) AuthUseCase {
	return &authUseCase{
		userRepo:     userRepo,
		auditRepo:    auditRepo,
		securityRepo: securityRepo,
		tokenService: tokenService,
		authService:  authService,
	}
}

// Login handles user authentication
func (uc *authUseCase) Login(ctx context.Context, req *types.LoginRequest) (*types.LoginResponse, error) {
	if req == nil {
		return nil, domainErrors.NewDomainError("INVALID_REQUEST", "Login request cannot be nil", domainErrors.ErrInvalidInput)
	}

	if req.Email == "" || req.Password == "" {
		return nil, domainErrors.NewDomainError("MISSING_CREDENTIALS", "Email and password are required", domainErrors.ErrInvalidInput)
	}

	// Get user by email or phone number
	var user *entity.User
	var err error

	if strings.Contains(req.Email, "@") {
		user, err = uc.userRepo.GetByEmail(ctx, req.Email)
	} else {
		user, err = uc.userRepo.GetByPhoneNumber(ctx, req.Email)
	}

	if err != nil {
		log.Printf("Error retrieving user %s: %v", req.Email, err)
		return nil, domainErrors.NewDomainError("USER_LOOKUP_FAILED", "Failed to retrieve user information", domainErrors.ErrInternalServer)
	}

	if user == nil {
		return nil, domainErrors.NewDomainError("USER_NOT_FOUND", "Invalid credentials", domainErrors.ErrUnauthorized)
	}

	// Check if user can login
	if !user.CanLogin() {
		var reason string
		if !user.IsActive {
			reason = "Account is deactivated"
		} else if user.Status != "active" {
			reason = "Account is not active"
		} else if !user.IsVerified() {
			reason = "Account verification required"
		} else {
			reason = "Account access restricted"
		}
		return nil, domainErrors.NewDomainError("LOGIN_BLOCKED", reason, domainErrors.ErrForbidden)
	}

	// Validate password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, domainErrors.NewDomainError("INVALID_CREDENTIALS", "Invalid credentials", domainErrors.ErrUnauthorized)
	}

	// Generate tokens
	tokenPair, err := uc.tokenService.GenerateTokenPair(user)
	if err != nil {
		log.Printf("Failed to generate tokens for user %s: %v", user.ID, err)
		return nil, domainErrors.NewDomainError("TOKEN_GENERATION_FAILED", "Failed to generate authentication tokens", domainErrors.ErrInternalServer)
	}

	// Update last login time
	now := time.Now()
	user.LastLoginAt = &now

	if err := uc.userRepo.Update(ctx, user); err != nil {
		log.Printf("Failed to update last login time for user %s: %v", user.ID, err)
		// Don't fail the login for this error, just log it
	}

	return &types.LoginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		ExpiresAt:    tokenPair.ExpiresAt,
		User:         *user,
	}, nil
}
