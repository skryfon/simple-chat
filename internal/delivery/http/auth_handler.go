package http

import (
	"github.com/gin-gonic/gin"

	"github.com/skryfon/collex/internal/domain/repository"
	"github.com/skryfon/collex/internal/usecase"
)

// AuthHandler handles HTTP requests for authentication
type AuthHandlerClean struct {
	authUseCase  usecase.AuthUseCase
	auditRepo    repository.AuditLogRepository
	securityRepo repository.SecurityEventRepository
}

// NewAuthHandlerClean creates a new clean architecture auth handler
func NewAuthHandlerClean(
	authUseCase usecase.AuthUseCase,
	auditRepo repository.AuditLogRepository,
	securityRepo repository.SecurityEventRepository,
) *AuthHandlerClean {
	return &AuthHandlerClean{
		authUseCase:  authUseCase,
		auditRepo:    auditRepo,
		securityRepo: securityRepo,
	}
}

// Login handles user login requests
func (h *AuthHandlerClean) Login(c *gin.Context) {

}

// RefreshToken handles token refresh requests
