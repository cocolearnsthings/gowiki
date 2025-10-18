package web

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"playground/wiki"
	"text/template"
)

// templateDir is computed at init. DATA_DIR must be set and points to the
// project root; templates live under <DATA_DIR>/web.
var templateDir string
var templates *template.Template

func init() {
	root := os.Getenv("ROOT_DIR")
	if root == "" {
		log.Fatalf("ROOT_DIR environment variable must be set")
	}
	templateDir = filepath.Join(root, "web")

	pattern := filepath.ToSlash(filepath.Join(templateDir, "*.html"))
	templates = template.Must(template.ParseGlob(pattern))
}

func RenderTemplate(w http.ResponseWriter, tmpl string, p *wiki.Page) {
	err := templates.ExecuteTemplate(w, tmpl+".html", p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
