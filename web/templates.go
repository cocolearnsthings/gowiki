package web

import (
	"gowiki/wiki"
	"net/http"
	"text/template"
)

const templateDir = "web/"

var templates = template.Must(template.ParseGlob(templateDir + "/*.html"))

func RenderTemplate(w http.ResponseWriter, tmpl string, p *wiki.Page) {
	err := templates.ExecuteTemplate(w, tmpl+".html", p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
