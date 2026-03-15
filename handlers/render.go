package handlers

import (
	"html/template"
	"net/http"
)

func Render(w http.ResponseWriter, tmpl string, data interface{}) {

	t := template.Must(template.ParseFiles(
		"templates/layout.html",
		"templates/"+tmpl,
	))

	err := t.Execute(w, data)
	if err != nil {
		http.Error(w, err.Error(), 500)
	}
}
