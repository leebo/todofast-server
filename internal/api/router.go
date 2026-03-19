package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/leebo/todofast-server/internal/api/handlers"
	"github.com/leebo/todofast-server/internal/api/middleware"
	"github.com/leebo/todofast-server/internal/repository"
)

// Router holds all route handlers
type Router struct {
	authHandler     *handlers.AuthHandler
	taskHandler     *handlers.TaskHandler
	categoryHandler *handlers.CategoryHandler
	jwtSecret       string
}

// NewRouter creates a new Router
func NewRouter(db *sqlx.DB, jwtSecret string) *Router {
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	return &Router{
		authHandler:     handlers.NewAuthHandler(userRepo, jwtSecret),
		taskHandler:     handlers.NewTaskHandler(taskRepo),
		categoryHandler: handlers.NewCategoryHandler(categoryRepo),
		jwtSecret:       jwtSecret,
	}
}

// Setup configures all routes
func (r *Router) Setup(engine *gin.Engine) {
	// Global middleware
	engine.Use(middleware.CORS())
	engine.Use(gin.Recovery())

	// Health check
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "todofast-server",
		})
	})

	// API routes
	api := engine.Group("/api/v1")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.authHandler.Register)
			auth.POST("/login", r.authHandler.Login)
			auth.POST("/refresh", r.authHandler.RefreshToken)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.Auth(r.jwtSecret))
		{
			// User profile
			protected.GET("/profile", r.authHandler.GetProfile)

			// Tasks
			tasks := protected.Group("/tasks")
			{
				tasks.GET("", r.taskHandler.List)
				tasks.POST("", r.taskHandler.Create)
				tasks.GET("/:id", r.taskHandler.Get)
				tasks.PUT("/:id", r.taskHandler.Update)
				tasks.DELETE("/:id", r.taskHandler.Delete)
				tasks.POST("/:id/toggle", r.taskHandler.ToggleComplete)
			}

			// Categories
			categories := protected.Group("/categories")
			{
				categories.GET("", r.categoryHandler.List)
				categories.POST("", r.categoryHandler.Create)
				categories.GET("/:id", r.categoryHandler.Get)
				categories.PUT("/:id", r.categoryHandler.Update)
				categories.DELETE("/:id", r.categoryHandler.Delete)
			}
		}
	}
}
