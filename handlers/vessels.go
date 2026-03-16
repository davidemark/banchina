package handlers

import (
	"banchina/models"
	"net/http"
	"strconv"
)

func VesselsPage(w http.ResponseWriter, r *http.Request) {
	vessels, err := models.GetAllVessels()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	Render(w, r, "vessels.html", models.PageData{
		Title: "Mezzi",
		Data:  vessels,
	})
}

func VesselCreate(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	vtype := models.VesselType(r.FormValue("type"))
	if err := models.CreateVessel(name, vtype); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderVesselTable(w)
}

func VesselUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	name := r.FormValue("name")
	vtype := models.VesselType(r.FormValue("type"))
	if err := models.UpdateVessel(id, name, vtype); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderVesselTable(w)
}

func VesselDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	if err := models.DeleteVessel(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderVesselTable(w)
}

// renderVesselTable è usato da HTMX per aggiornare solo la tabella
func renderVesselTable(w http.ResponseWriter) {
	vessels, err := models.GetAllVessels()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	RenderPartial(w, "partials/vessel_table.html", vessels)
}
