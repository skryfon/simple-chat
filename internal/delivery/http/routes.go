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

	// Create handlers using the container (avoiding import cycle)
	chatHandler := NewChatHandlerClean(
		container.GetChatUseCase(),
	)

	chatGroup := router.Group("/api/chat")
	{
		// Public route - no auth required
		chatGroup.POST("/join", chatHandler.JoinChat)
		chatGroup.POST("/login", chatHandler.JoinChat) // Add alias for frontend compatibility

		// Protected routes - require authentication
		authenticated := chatGroup.Group("")

		// Room operations
		authenticated.POST("/rooms", chatHandler.CreateRoom)
		authenticated.GET("/rooms", chatHandler.GetUserRooms)

		// Message operations
		authenticated.POST("/messages", chatHandler.SendMessage)
		authenticated.GET("/messages", chatHandler.GetMessages)
		authenticated.PUT("/messages/:id", chatHandler.EditMessage)
		authenticated.DELETE("/messages/:id", chatHandler.DeleteMessage)

	}
}

// SetupRoutesWithContainer is a convenience function that creates both container and routes
// This is kept for future extensibility but currently unused
