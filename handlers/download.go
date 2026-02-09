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
	slog.Debug("Клиент подключился к скачиванию...")

	// Set headers so browser understands this is a file
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", mime.TypeByExtension(filename))

	err := pipe.Flush(c.Writer)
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
