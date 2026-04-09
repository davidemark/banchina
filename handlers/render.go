package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"bytes"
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
	"italianMonthName": func(m int) string {
		months := []string{"", "Gennaio", "Febbraio", "Marzo", "Aprile",
			"Maggio", "Giugno", "Luglio", "Agosto",
			"Settembre", "Ottobre", "Novembre", "Dicembre"}
		if m >= 1 && m <= 12 {
			return months[m]
		}
		return ""
	},
	"isWeekend": func(wd string) bool {
		return wd == "Sab" || wd == "Dom"
	},
	"weekdays": func() []map[string]string {
		return []map[string]string{
			{"Key": "mon", "Label": "Lun"},
			{"Key": "tue", "Label": "Mar"},
			{"Key": "wed", "Label": "Mer"},
			{"Key": "thu", "Label": "Gio"},
			{"Key": "fri", "Label": "Ven"},
			{"Key": "sat", "Label": "Sab"},
			{"Key": "sun", "Label": "Dom"},
		}
	},
}

func noCache(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")
}

func Render(w http.ResponseWriter, r *http.Request, tmpl string, pd models.PageData) {
	noCache(w)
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
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout.html", pd); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write(buf.Bytes())
}

func RenderPartial(w http.ResponseWriter, partial string, data any) {
	noCache(w)
	t, err := template.New("").Funcs(templateFuncs).ParseFiles("templates/" + partial)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	name := filepath.Base(partial)
	name = name[:len(name)-5]
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write(buf.Bytes())
}

func RenderTyped(w http.ResponseWriter, r *http.Request, tmpl string, data any) {
	noCache(w)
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
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout.html", data); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write(buf.Bytes())
}
