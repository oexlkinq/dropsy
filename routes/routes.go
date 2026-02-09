package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/oexlkinq/dropsy/handlers"
)

// SetupRoutes sets up all application routes
func SetupRoutes(router *gin.Engine) {
	// Upload route - only accepts POST requests
	router.POST("/up", handlers.UploadHandler)

	// Download route - only accepts GET requests
	router.GET("/down", handlers.DownloadHandler)
}
