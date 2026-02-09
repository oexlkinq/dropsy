package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/oexlkinq/dropsy/handlers"
)

// SetupRoutes sets up all application routes
func SetupRoutes(router *gin.Engine) {
	// Upload route - generates ID and redirects
	router.POST("/up", handlers.UploadHandler)

	// Upload process route - handles actual upload
	router.POST("/up/:id", handlers.UploadProcessHandler)

	// Download route - only accepts GET requests
	router.GET("/down/:id", handlers.DownloadHandler)

	// Upload page route - serves HTML form with pre-generated ID
	router.GET("/up", handlers.UploadPageHandler)
}
