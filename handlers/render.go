package handlers

import (
	"banchina/models"
	"html/template"
	"net/http"
	"path/filepath"
)

func Render(w http.ResponseWriter, tmpl string, pd models.PageData) {
	// Costruiamo la lista di file: layout + partials + pagina specifica
	files := []string{
		"templates/layout.html",
		"templates/" + tmpl,
	}

	// Aggiungiamo i partials se esistono
	partials, _ := filepath.Glob("templates/partials/*.html")
	files = append(files, partials...)

	t, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	err = t.ExecuteTemplate(w, "layout.html", pd)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}
