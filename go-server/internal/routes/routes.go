package routes

import (
	"database/sql"
	"go-server/internal/handler"
	"go-server/internal/repository"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(r *gin.Engine, db *sql.DB) {

	userRepo := repository.NewUserRepository(db)
	assetRepo := repository.NewAssetRepository(db)
	taskRepo := repository.NewMaintenanceTaskRepository(db)
	logRepo := repository.NewMaintenanceLogRepository(db)
	providerRepo := repository.NewServiceProviderRepository(db)

	userHandler := handler.NewUserHandler(userRepo)
	assetHandler := handler.NewAssetHandler(assetRepo)
	taskHandler := handler.NewMaintenanceTaskHandler(taskRepo)
	logHandler := handler.NewMaintenanceLogHandler(logRepo, taskRepo)
	providerHandler := handler.NewServiceProviderHandler(providerRepo)

	// API v1 group
	api := r.Group("/api/v1")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "healthy",
				"service": "Maintainly API",
				"version": "1.0.0",
			})
		})

		// User routes
		users := api.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("", userHandler.GetAllUsers)
			users.GET("/:id", userHandler.GetUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)

			// User's assets
			users.GET("/:id/assets", assetHandler.GetAssetsByUser)

			// User's service providers
			users.GET("/:id/providers", providerHandler.GetProvidersByUser)
		}

		// Asset routes
		assets := api.Group("/assets")
		{
			assets.POST("", assetHandler.CreateAsset)
			assets.GET("", assetHandler.GetAllAssets)
			assets.GET("/:id", assetHandler.GetAsset)
			assets.PUT("/:id", assetHandler.UpdateAsset)
			assets.DELETE("/:id", assetHandler.DeleteAsset)

			// Asset's maintenance tasks
			assets.GET("/:id/tasks", taskHandler.GetTasksByAsset)
		}

		// Maintenance Task routes
		tasks := api.Group("/tasks")
		{
			tasks.POST("", taskHandler.CreateTask)
			tasks.GET("", taskHandler.GetAllTasks)
			tasks.GET("/:id", taskHandler.GetTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)

			// Task's maintenance logs
			tasks.GET("/:id/logs", logHandler.GetLogsByTask)
		}

		// Maintenance Log routes
		logs := api.Group("/logs")
		{
			logs.POST("", logHandler.CreateLog)
			logs.GET("", logHandler.GetAllLogs)
			logs.GET("/:id", logHandler.GetLog)
			logs.PUT("/:id", logHandler.UpdateLog)
			logs.DELETE("/:id", logHandler.DeleteLog)
		}

		// Service Provider routes
		providers := api.Group("/providers")
		{
			providers.POST("", providerHandler.CreateProvider)
			providers.GET("", providerHandler.GetAllProviders)
			providers.GET("/:id", providerHandler.GetProvider)
			providers.PUT("/:id", providerHandler.UpdateProvider)
			providers.DELETE("/:id", providerHandler.DeleteProvider)
		}

		// Maintenance management routes
		maintenance := api.Group("/maintenance")
		{
			// Get upcoming maintenance tasks (with optional days parameter)
			maintenance.GET("/upcoming", logHandler.GetUpcomingMaintenanceTasks)
		}
	}

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
