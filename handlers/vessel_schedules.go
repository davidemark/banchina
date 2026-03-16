package handlers

import (
	"banchina/models"
	"net/http"
	"strconv"
)

func VesselSchedulesPage(w http.ResponseWriter, r *http.Request) {
	schedules, err := models.GetAllVesselSchedules()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	vessels, err := models.GetAllVessels()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	bases, err := models.GetAllBases()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	Render(w, r, "vessel_schedules.html", models.PageData{
		Title: "Orari mezzi",
		Data: struct {
			Schedules []models.VesselSchedule
			Vessels   []models.Vessel
			Bases     []models.Base
		}{schedules, vessels, bases},
	})
}

func VesselScheduleCreate(w http.ResponseWriter, r *http.Request) {
	vesselID, _ := strconv.Atoi(r.FormValue("vessel_id"))
	fromBaseID, _ := strconv.Atoi(r.FormValue("from_base_id"))
	toBaseID, _ := strconv.Atoi(r.FormValue("to_base_id"))

	err := models.CreateVesselSchedule(
		vesselID, fromBaseID, toBaseID,
		r.FormValue("departure_time"),
		r.FormValue("arrival_time"),
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/orari-mezzi", http.StatusSeeOther)
}

func VesselScheduleUpdate(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	vesselID, _ := strconv.Atoi(r.FormValue("vessel_id"))
	fromBaseID, _ := strconv.Atoi(r.FormValue("from_base_id"))
	toBaseID, _ := strconv.Atoi(r.FormValue("to_base_id"))

	err := models.UpdateVesselSchedule(
		id, vesselID, fromBaseID, toBaseID,
		r.FormValue("departure_time"),
		r.FormValue("arrival_time"),
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/orari-mezzi", http.StatusSeeOther)
}

func VesselScheduleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	if err := models.DeleteVesselSchedule(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/orari-mezzi", http.StatusSeeOther)
}
