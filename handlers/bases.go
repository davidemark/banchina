package handlers

import (
	"banchina/models"
	"net/http"
	"strconv"
)

func BasesPage(w http.ResponseWriter, r *http.Request) {
	bases, err := models.GetAllBases()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	Render(w, r, "bases.html", models.PageData{
		Title: "Basi",
		Data:  bases,
	})
}

func BaseCreate(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	if err := models.CreateBase(name); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderBaseTable(w)
}

func BaseUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	name := r.FormValue("name")
	if err := models.UpdateBase(id, name); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderBaseTable(w)
}

func BaseDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	if err := models.DeleteBase(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderBaseTable(w)
}

func renderBaseTable(w http.ResponseWriter) {
	bases, err := models.GetAllBases()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	RenderPartial(w, "partials/base_table.html", bases)
}
