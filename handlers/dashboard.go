package handlers

import (
	"banchina/models"
	"net/http"
)

type DashboardData struct {
	VesselCount int
	BaseCount   int
}

func DashboardPage(w http.ResponseWriter, r *http.Request) {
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
	Render(w, r, "dashboard.html", models.PageData{
		Title: "Dashboard",
		Data: DashboardData{
			VesselCount: len(vessels),
			BaseCount:   len(bases),
		},
	})
}
