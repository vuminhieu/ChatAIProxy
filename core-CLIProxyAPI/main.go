package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"github.com/hieuvm/chatAIproxy/core-CLIProxyAPI/config"
	"github.com/hieuvm/chatAIproxy/core-CLIProxyAPI/handlers"
	"github.com/hieuvm/chatAIproxy/core-CLIProxyAPI/middleware"
)

func main() {
	cfg := config.Load()

	// Set Gin mode
	if !cfg.Debug {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS configuration for frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowOrigins,
		AllowMethods:     []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))

	// Initialize handlers
	chatHandler := handlers.NewChatHandler(cfg.AuthStore, cfg.GeminiRegion, cfg.GeminiProject)
	modelsHandler := handlers.NewModelsHandler()
	authHandler := handlers.NewAuthHandler(cfg.AuthStore, cfg.CLIProxyBinary)

	// Health check (unprotected)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Auth routes (unprotected - for OAuth2 login flow)
	auth := r.Group("/auth")
	{
		auth.GET("/login", authHandler.Login)
		auth.GET("/status", authHandler.Status)
		auth.GET("/accounts", authHandler.ListAccounts)
		auth.DELETE("/accounts/:id", authHandler.DeleteAccount)
	}

	// API routes (protected with API key)
	v1 := r.Group("/v1", middleware.APIKeyAuth(cfg.APIKey))
	{
		v1.POST("/chat/completions", chatHandler.Completions)
		v1.GET("/models", modelsHandler.List)
	}

	log.Printf("Server starting on :%s", cfg.Port)
	log.Printf("Health check: http://localhost:%s/health", cfg.Port)
	log.Printf("CLIProxyAPI binary: %s", cfg.CLIProxyBinary)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
