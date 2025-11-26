package main

// @title Maintainly API
// @version 1.0.0
// @description API untuk sistem manajemen maintenance aset. Maintainly membantu Anda melacak aset, jadwal maintenance, dan service provider dengan mudah.
// @description
// @description **Features:**
// @description - User management
// @description - Asset tracking
// @description - Maintenance task scheduling
// @description - Maintenance log history
// @description - Service provider management
// @description
// @description **Base URL:** http://localhost:80/api/v1

// @contact.name Maintainly API Support
// @contact.email support@maintainly.com

// @host localhost:80
// @BasePath /api/v1

// @schemes http https

import (
	"go-server/config"
	_ "go-server/docs" // Import generated docs
	"go-server/internal/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to database
	config.ConnectDatabase()
	log.Println("✅ Database connection established")

	// Setup Gin router
	r := gin.Default()

	// Setup CORS middleware (allow all origins for development) e
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Root endpoint
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Maintainly API",
			"version": "1.0.0",
			"docs":    "/api/v1/health",
		})
	})

	// Setup all routes
	routes.SetupRoutes(r, config.DB)

	// Start server
	port := ":80"
	log.Printf("🚀 Server starting on port %s", port)
	if err := r.Run(port); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
