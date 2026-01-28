package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/gin-gonic/gin"

	"galenai-assignment/config"
	"galenai-assignment/database"
	"galenai-assignment/middleware"
	"galenai-assignment/routes"
	"galenai-assignment/utils"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Set JWT secret
	utils.SetJWTSecret(cfg.JWTSecret)

	// Connect to database
	if err := database.ConnectDB(cfg); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.CloseDB()

	// Run migrations
	if err := runMigrations(cfg); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Setup Gin router
	r := gin.Default()

	// Add error recovery middleware
	r.Use(middleware.ErrorHandler())

	// Setup routes
	routes.SetupRoutes(r)

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Start server
	port := fmt.Sprintf(":%s", cfg.ServerPort)
	fmt.Printf("Server starting on port %s\n", cfg.ServerPort)
	if err := r.Run(port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func runMigrations(cfg *config.Config) error {
	// Get the absolute path to migrations directory
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	migrationsPath := filepath.Join(wd, "database", "migrations")
	// golang-migrate expects forward slashes in file URLs, especially on Windows.
	migrationsURL := "file://" + filepath.ToSlash(migrationsPath)
	
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	m, err := migrate.New(migrationsURL, dbURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Run migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	fmt.Println("Database migrations completed successfully")
	return nil
}
