package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"html/template"
	"net/http"
	"path/filepath"
)

var templateFuncs = template.FuncMap{
	"prevMonth": func(m int) int {
		if m == 1 {
			return 12
		}
		return m - 1
	},
	"nextMonth": func(m int) int {
		if m == 12 {
			return 1
		}
		return m + 1
	},
	"deref": func(p *int) int {
		if p == nil {
			return 0
		}
		return *p
	},
	"isSelectedBase": func(baseID int, userBaseID *int) bool {
		if userBaseID == nil {
			return false
		}
		return *userBaseID == baseID
	},
}

func Render(w http.ResponseWriter, r *http.Request, tmpl string, pd models.PageData) {
	if u, ok := r.Context().Value(middlewares.UserKey).(*models.User); ok {
		pd.User = u
	}

	files := []string{
		"templates/layout.html",
		"templates/" + tmpl,
	}
	partials, _ := filepath.Glob("templates/partials/*.html")
	files = append(files, partials...)

	t, err := template.New("").Funcs(templateFuncs).ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := t.ExecuteTemplate(w, "layout.html", pd); err != nil {
		http.Error(w, err.Error(), 500)
	}
}

func RenderPartial(w http.ResponseWriter, partial string, data any) {
	t, err := template.New("").Funcs(templateFuncs).ParseFiles("templates/" + partial)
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
