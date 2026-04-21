package main

import (
	"authserver/internal/config"
	"authserver/internal/database"
	"authserver/internal/handlers"
	"authserver/internal/middleware"
	"authserver/internal/repository"
	_ "embed"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed web/index.html
var indexHTML string

func main() {
	cfg := config.Load()

	db, err := database.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	adminRepo := repository.NewAdminRepository(db)
	keyRepo := repository.NewKeyRepository(db)

	authHandler := handlers.NewAuthHandler(cfg, adminRepo)
	if err := authHandler.EnsureDefaultAdmin(); err != nil {
		log.Fatalf("failed to ensure default admin: %v", err)
	}

	keyHandler := handlers.NewKeyHandler(keyRepo)

	r := gin.Default()

	// Web UI
	r.GET("/", func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(http.StatusOK, indexHTML)
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Admin auth
	r.POST("/admin/login", authHandler.Login)

	// API key management (requires JWT)
	api := r.Group("/api", middleware.JWTAuth(cfg))
	{
		api.POST("/keys", keyHandler.CreateKey)
		api.GET("/keys", keyHandler.ListKeys)
		api.GET("/keys/:id", keyHandler.GetKey)
		api.DELETE("/keys/:id", keyHandler.DeleteKey)
		api.PUT("/keys/:id/expiry", keyHandler.UpdateKeyExpiry)
	}

	// Key verification (public)
	r.POST("/api/keys/verify", keyHandler.VerifyKey)

	log.Printf("server starting on %s", cfg.ServerAddr)
	if err := r.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
