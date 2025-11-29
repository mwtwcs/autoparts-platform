package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/autoparts-platform/backend/config"
	productApp "github.com/yourorg/autoparts-platform/backend/internal/application/product"
	"github.com/yourorg/autoparts-platform/backend/internal/infrastructure/postgres"
	"github.com/yourorg/autoparts-platform/backend/internal/presentation/rest"
	"github.com/yourorg/autoparts-platform/backend/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.Init(cfg.Logging.Level, cfg.Logging.Format)
	log := logger.GetLogger()

	log.Info("Starting AutoParts Platform Server")
	log.Infof("Environment: %s", cfg.Server.Environment)

	// Connect to PostgreSQL
	log.Info("Connecting to PostgreSQL...")
	db, err := postgres.New(&cfg.Database, log)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	// Initialize repositories
	productRepo := postgres.NewProductRepository(db, log)

	// Initialize services
	productService := productApp.NewService(productRepo, log)

	// Setup HTTP server
	if !cfg.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(rest.LoggerMiddleware(log))
	router.Use(rest.CORSMiddleware(cfg.CORS))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		// Check database health
		if err := db.Health(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":   "unhealthy",
				"database": "unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"version":  "1.0.0",
			"database": "connected",
		})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Product routes
		rest.RegisterProductRoutes(v1, productService, log)
	}

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Graceful shutdown
	go func() {
		log.Infof("Server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Errorf("Server forced to shutdown: %v", err)
	}

	log.Info("Server stopped")
}