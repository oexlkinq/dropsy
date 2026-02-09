package templates

import (
	_ "embed"
	"html/template"
)

//go:embed upload.tmpl
var uploadTemplateHTML string

// UploadTemplate contains the parsed HTML template for the upload page
var UploadTemplate = template.Must(template.New("upload.tmpl").Parse(uploadTemplateHTML))
