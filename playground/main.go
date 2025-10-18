package main

import (
	"playground/web"
	"playground/wiki"
	"log"
	"net/http"
	"regexp"
)

var viewPath = regexp.MustCompile("^/(view)/([a-zA-Z0-9]+)$")
var editPath = regexp.MustCompile("^/(edit)/([a-zA-Z0-9]+)$")
var savePath = regexp.MustCompile("^/(save)/([a-zA-Z0-9]+)$")

func viewHandler(w http.ResponseWriter, r *http.Request, title string) {
	p, _ := wiki.LoadPage(title)
	if p == nil {
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	}
	web.RenderTemplate(w, "view", p)
}

func editHandler(w http.ResponseWriter, r *http.Request, title string) {
	log.Println("Editing page:", title)

	p, err := wiki.LoadPage(title)
	if err != nil {
		log.Println("Page not found, creating new page:", title)
		p = &wiki.Page{Title: title}
	}
	web.RenderTemplate(w, "edit", p)
}

func saveHandler(w http.ResponseWriter, r *http.Request, title string) {
	body := r.FormValue("body")

	p := &wiki.Page{Title: title, Body: []byte(body)}
	err := p.Save()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/view/"+title, http.StatusFound)
}

func main() {
	http.HandleFunc("/view/", wiki.MakeHandler(viewHandler, viewPath))
	http.HandleFunc("/edit/", wiki.MakeHandler(editHandler, editPath))
	http.HandleFunc("/save/", wiki.MakeHandler(saveHandler, savePath))
	log.Println("Starting server on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
