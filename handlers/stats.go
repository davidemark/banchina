package handlers

import (
	"banchina/models"
	"net/http"
	"strconv"
	"time"
)

type StatsPageData struct {
	Year          int
	Month         int
	SheetTypeName string
	Result        *models.StatsResult
	Years         []int
	SheetTypes    []models.ServiceSheetType
}

func StatsPage(w http.ResponseWriter, r *http.Request) {
	now := time.Now()

	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	month, _ := strconv.Atoi(r.URL.Query().Get("month"))
	sheetTypeName := r.URL.Query().Get("sheet_type")

	if year == 0 {
		year = now.Year()
	}
	if month == 0 {
		month = int(now.Month())
	}

	result, err := models.GetStats(year, month, sheetTypeName)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	years := []int{now.Year() - 1, now.Year(), now.Year() + 1}
	sheetTypes, _ := models.GetAllSheetTypes()

	Render(w, r, "stats.html", models.PageData{
		Title: "Statistiche",
		Data: StatsPageData{
			Year:          year,
			Month:         month,
			SheetTypeName: sheetTypeName,
			Result:        result,
			Years:         years,
			SheetTypes:    sheetTypes,
		},
	})
}
