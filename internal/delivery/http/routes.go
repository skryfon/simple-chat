package http

import (
	"github.com/gin-gonic/gin"
	"github.com/skryfon/collex/internal/delivery/http/middleware"
	"github.com/skryfon/collex/internal/infrastructure/container"
)

// SetupCleanRoutes configures all routes using clean architecture
func SetupCleanRoutes(router *gin.Engine, container *container.Container) {
	// Add CORS middleware first (before any routes)
	router.Use(middleware.CORS(container.Config))

	// Health check routes (no rate limiting)
	healthHandler := NewHealthHandler(container.Database)
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/ready", healthHandler.ReadinessCheck)
	router.GET("/live", healthHandler.LivenessCheck)
	router.GET("/health/detailed", healthHandler.DetailedHealthCheck)
	router.GET("/health/database", healthHandler.DatabaseHealthCheck)
	router.GET("/metrics", healthHandler.Metrics)

	// API routes with rate limiting
	api := router.Group("/api")
	api.Use(middleware.GlobalRateLimit(1000)) // Global rate limit of 1000 requests per minute

	// Create handlers using the container (avoiding import cycle)
	authHandler := NewAuthHandlerClean(
		container.AuthUseCase,
		container.AuditLogRepository,
		container.SecurityRepository,
	)

	// Authentication routes (public)
	authRoutes := api.Group("/auth")
	{
		authRoutes.POST("/login", authHandler.Login)

	}

}

// SetupRoutesWithContainer is a convenience function that creates both container and routes
// This is kept for future extensibility but currently unused
