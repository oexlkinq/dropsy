package main

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/oexlkinq/dropsy/middleware"
	"github.com/oexlkinq/dropsy/routes"
	"github.com/oexlkinq/dropsy/templates"
)

func main() {
	// Set log level
	slog.SetLogLoggerLevel(slog.LevelDebug)

	// Set Gin to release mode in production
	gin.SetMode(gin.ReleaseMode)

	// Create Gin router
	router := gin.New()

	// Set HTML template
	router.SetHTMLTemplate(templates.UploadTemplate)

	// Add middleware
	router.Use(gin.Recovery())                 // Recovery middleware
	router.Use(middleware.LoggingMiddleware()) // Custom logging middleware

	// Setup routes
	routes.SetupRoutes(router)

	slog.Info("Сервер запущен на :8080")

	err := router.Run(":8080")
	if err != nil {
		slog.Error(err.Error())
	}
}
