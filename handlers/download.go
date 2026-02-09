package handlers

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"net/http"

	"github.com/gin-gonic/gin"
)

// DownloadHandler handles file downloads
func DownloadHandler(c *gin.Context) {
	id := c.Param("id")

	// Get connection from manager
	conn := connectionsManager.Get(id)
	if conn == nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	slog.Debug("Клиент подключился к скачиванию...")

	// Set headers so browser understands this is a file
	c.Header("Content-Disposition", "attachment; filename="+conn.Filename)
	c.Header("Content-Type", mime.TypeByExtension(conn.Filename))

	// Clean up connection after download
	defer connectionsManager.Remove(id)

	err := conn.Piper.Flush(c.Writer)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			// complete request with error about missing data
			slog.Debug("Client canceled download")
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		slog.Error("Failed to flush pipe", "error", err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	slog.Debug("Скачивание завершено")
}
