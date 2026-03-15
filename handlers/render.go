package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"html/template"
	"net/http"
	"path/filepath"
)

func Render(w http.ResponseWriter, r *http.Request, tmpl string, pd models.PageData) {
	// inietta l'utente loggato se presente nel context
	if u, ok := r.Context().Value(middlewares.UserKey).(*models.User); ok {
		pd.User = u
	}

	files := []string{
		"templates/layout.html",
		"templates/" + tmpl,
	}
	partials, _ := filepath.Glob("templates/partials/*.html")
	files = append(files, partials...)

	t, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := t.ExecuteTemplate(w, "layout.html", pd); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func RenderPartial(w http.ResponseWriter, partial string, data any) {
	t, err := template.ParseFiles("templates/" + partial)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	name := filepath.Base(partial)
	name = name[:len(name)-5]
	if err := t.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), 500)
	}
}
