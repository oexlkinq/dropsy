package handlers

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/oexlkinq/dropsy/services/connections"
	"github.com/oexlkinq/dropsy/services/piper"
	"github.com/oexlkinq/dropsy/services/pwgen"
)

var connectionsManager = connections.NewManager()

// UploadHandler generates a connection ID and redirects to the upload process endpoint
func UploadHandler(c *gin.Context) {
	id := pwgen.GeneratePassword()
	c.Redirect(http.StatusTemporaryRedirect, "/up/"+id)
}

// UploadPageHandler serves the HTML upload form with a pre-generated ID
func UploadPageHandler(c *gin.Context) {
	id := pwgen.GeneratePassword()
	c.HTML(http.StatusOK, "upload.tmpl", gin.H{
		"ID": id,
	})
}

// UploadProcessHandler handles the actual file upload process
func UploadProcessHandler(c *gin.Context) {
	id := c.Param("id")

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

		filename := part.FileName()
		if filename == "" {
			continue
		}

		slog.Debug("Началась загрузка файла...")

		pipe := piper.New(c.Request.Context(), time.Second*10)

		// Store connection in manager
		conn := &connections.Connection{
			Piper:    pipe,
			Filename: filename,
		}
		connectionsManager.Store(id, conn)

		// Clean up anyway
		defer connectionsManager.Remove(id)

		_, err = io.Copy(pipe, part)
		if err != nil {
			slog.Error("Failed to copy data to pipe", "error", err)
			// Check if it's a buffer overflow error
			if errors.Is(err, piper.ErrBufferSizeExceeded) {
				c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{"error": "File too large"})
			} else {
				c.AbortWithStatus(http.StatusInternalServerError)
			}
			return
		}

		// declare that piping is complete
		pipe.Done()

		slog.Debug("загрузка завершена")

		c.String(http.StatusOK, "done")
		return
	}
}
