package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/oexlkinq/dropsy/services/pwgen"
)

// UpAskHandler generates a connection ID and redirects to the upload process endpoint
func UpAskHandler(c *gin.Context) {
	id := pwgen.GeneratePassword()
	c.Redirect(http.StatusTemporaryRedirect, "/up/"+id)
}

// UpPageHandler serves the HTML upload form with a pre-generated ID
func UpPageHandler(c *gin.Context) {
	id := pwgen.GeneratePassword()
	c.HTML(http.StatusOK, "upload.tmpl", gin.H{
		"ID": id,
	})
}
