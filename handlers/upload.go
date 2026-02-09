package handlers

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/oexlkinq/dropsy/services/piper"
)

var pipe *piper.Piper
var filename = "still no files"

// UploadHandler handles file uploads
func UploadHandler(c *gin.Context) {
	// Read multipart form
	reader, err := c.Request.MultipartReader()
	if err != nil {
		slog.Error("Failed to read multipart form", "error", err)
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	for {
		part, err := reader.NextPart()
		if err != nil {
			// if form ended and there were no files
			if errors.Is(err, io.EOF) {
				return
			}

			slog.Error("Failed to read form part", "error", err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		defer part.Close()

		filename = part.FileName()
		if filename == "" {
			continue
		}

		slog.Debug("Началась загрузка файла...")

		pipe = piper.New(c.Request.Context(), time.Second*10)

		_, err = io.Copy(pipe, part)
		if err != nil {
			slog.Error("Failed to copy data to pipe", "error", err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		// declare that piping is complete
		pipe.Done()

		slog.Debug("загрузка завершена")
	}
}
