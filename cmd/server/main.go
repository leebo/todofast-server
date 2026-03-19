package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/leebo/todofast-server/internal/api"
	"github.com/leebo/todofast-server/internal/database"
)

var db *sqlx.DB

func main() {
	// Load environment
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:postgres@localhost:5432/todofast?sslmode=disable"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
		log.Println("Warning: Using default JWT secret. Set JWT_SECRET environment variable!")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Connect to database
	var err error
	cfg := database.DefaultConfig(databaseURL)
	db, err = database.Connect(cfg)
	if err != nil {
		log.Printf("Warning: Failed to connect to database: %v", err)
		log.Println("Starting server without database connection...")
	} else {
		log.Println("Connected to database")
		defer db.Close()
	}

	// Setup Gin
	gin.SetMode(gin.ReleaseMode)
	if os.Getenv("GIN_MODE") == "debug" {
		gin.SetMode(gin.DebugMode)
	}

	engine := gin.New()
	engine.Use(gin.Logger())

	// Setup routes
	router := api.NewRouter(db, jwtSecret)
	router.Setup(engine)

	// Start server
	log.Printf("TodoFast Server starting on port %s", port)
	if err := engine.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
