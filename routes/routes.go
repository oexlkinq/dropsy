package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/oexlkinq/dropsy/handlers"
	"github.com/oexlkinq/dropsy/services/connections"
)

// SetupRoutes sets up all application routes
func SetupRoutes(router *gin.Engine) {
	// Upload route - generates ID and redirects
	router.POST("/up", handlers.UpAskHandler)

	connMgr := connections.NewManager()

	// Upload process route - handles actual upload
	router.POST("/up/:id", handlers.NewUpPipingHandler(connMgr))

	// Download route - only accepts GET requests
	router.GET("/down/:id", handlers.NewDownloadHandler(connMgr))

	// Upload page route - serves HTML form with pre-generated ID
	router.GET("/up", handlers.UpPageHandler)
}
