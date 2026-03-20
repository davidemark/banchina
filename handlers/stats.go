package handlers

import (
	"banchina/models"
	"net/http"
	"strconv"
	"time"
)

type StatsPageData struct {
	Year        int
	Month       int
	VesselType  string
	Result      *models.StatsResult
	Years       []int
	VesselTypes []string
}

func StatsPage(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	month, _ := strconv.Atoi(r.URL.Query().Get("month"))
	vesselType := r.URL.Query().Get("vessel_type")

	if year == 0 {
		year = now.Year()
	}
	if month == 0 {
		month = int(now.Month())
	}

	result, err := models.GetStats(year, month, vesselType)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	years := []int{now.Year() - 1, now.Year(), now.Year() + 1}

	Render(w, r, "stats.html", models.PageData{
		Title: "Statistiche",
		Data: StatsPageData{
			Year:       year,
			Month:      month,
			VesselType: vesselType,
			Result:     result,
			Years:      years,
			VesselTypes: []string{
				"Veloce",
				"Nave",
				"Mini Crociera",
				"Nave Cisterna",
			},
		},
	})
}
