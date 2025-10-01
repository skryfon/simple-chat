package container

import (
	"github.com/skryfon/collex/internal/domain/repository"
	"github.com/skryfon/collex/internal/domain/service"
	"github.com/skryfon/collex/internal/infrastructure/database"
	"github.com/skryfon/collex/internal/infrastructure/persistence"
	infraService "github.com/skryfon/collex/internal/infrastructure/service"
	"github.com/skryfon/collex/internal/usecase"
	"github.com/skryfon/collex/pkg/config"
)

// Container holds all application dependencies following clean architecture
type Container struct {
	// Configuration
	Config *config.Config

	// Infrastructure Layer
	Database *database.Database

	// Repository Layer (Infrastructure -> Domain)
	UserRepository repository.UserRepository
	ChatRepository repository.ChatRepository

	// Domain Services
	AuthService  service.AuthService
	TokenService service.TokenService

	// Use Cases (Application Layer)
	ChatUseCase usecase.ChatUseCase
}

// NewContainer creates a new dependency injection container
func NewContainer(config *config.Config, db *database.Database) *Container {
	container := &Container{
		Config:   config,
		Database: db,
	}

	// Initialize repositories (Infrastructure Layer)
	container.initRepositories()

	// Initialize domain services
	container.initDomainServices()

	// Initialize use cases (Application Layer)
	container.initUseCases()

	return container
}

// initRepositories initializes all repository implementations
func (c *Container) initRepositories() {
	c.UserRepository = persistence.NewUserRepository(c.Database.DB)
	c.ChatRepository = persistence.NewChatRepository(c.Database.DB)

}

// initDomainServices initializes domain services
func (c *Container) initDomainServices() {
	c.TokenService = infraService.NewTokenService(c.Config)
	c.AuthService = infraService.NewAuthService(c.UserRepository)
}

// initUseCases initializes all use cases
func (c *Container) initUseCases() {
	c.ChatUseCase = usecase.NewChatUseCase(
		c.ChatRepository,
	)
}

// GetAuthUseCase returns the authentication use case
// GetChatUseCase returns the chat use case
func (c *Container) GetChatUseCase() usecase.ChatUseCase {
	return c.ChatUseCase
}

// GetTokenService returns the token service
func (c *Container) GetTokenService() service.TokenService {
	return c.TokenService
}

// GetAuthService returns the authentication service
func (c *Container) GetAuthService() service.AuthService {
	return c.AuthService
}

// GetUserRepository returns the user repository
func (c *Container) GetUserRepository() repository.UserRepository {
	return c.UserRepository
}

// GetChatRepository returns the chat repository
