package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"net/http"
	"strconv"
	"time"
)

type ShiftsPageData struct {
	Year      int
	Month     int
	MonthName string
	Days      []ShiftDayRow
	Users     []models.User
	Bases     []models.Base
}

type ShiftDayRow struct {
	Date       string
	DayNum     int
	Weekday    string
	BaseShifts map[int][]models.Shift // base_id -> shifts
}

func ShiftsPage(w http.ResponseWriter, r *http.Request) {
	year, month := currentYearMonth(r)

	shiftsMap, err := models.GetShiftsByMonth(year, month)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	users, err := models.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	bases, err := models.GetAllBases()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	days := buildDayRows(year, month, shiftsMap)

	Render(w, r, "shifts.html", models.PageData{
		Title: "Turni",
		Data: ShiftsPageData{
			Year:      year,
			Month:     month,
			MonthName: italianMonth(month),
			Days:      days,
			Users:     users,
			Bases:     bases,
		},
	})
}

func ShiftsGenerate(w http.ResponseWriter, r *http.Request) {
	year, month := currentYearMonth(r)
	if err := models.GenerateMonthlyShifts(year, month); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/turni", http.StatusSeeOther)
}

func ShiftUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	userID, _ := strconv.Atoi(r.FormValue("user_id"))
	baseID, _ := strconv.Atoi(r.FormValue("base_id"))
	slot := models.SlotType(r.FormValue("slot"))

	if err := models.UpdateShift(id, userID, baseID, slot); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func ShiftCreate(w http.ResponseWriter, r *http.Request) {
	userID, _ := strconv.Atoi(r.FormValue("user_id"))
	baseID, _ := strconv.Atoi(r.FormValue("base_id"))
	date := r.FormValue("date")
	slot := models.SlotType(r.FormValue("slot"))

	if err := models.CreateShift(userID, baseID, date, slot); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func ShiftDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	if err := models.DeleteShift(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// UserShiftsPage — vista turni per l'utente loggato
func UserShiftsPage(w http.ResponseWriter, r *http.Request) {
	u, ok := r.Context().Value(middlewares.UserKey).(*models.User)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	year, month := currentYearMonth(r)
	shifts, err := models.GetShiftsByUser(u.ID, year, month)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	Render(w, r, "user_shifts.html", models.PageData{
		Title: "I miei turni",
		Data: struct {
			Year      int
			Month     int
			MonthName string
			Shifts    []models.Shift
		}{year, month, italianMonth(month), shifts},
	})
}

// helpers

func currentYearMonth(r *http.Request) (int, int) {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())
	if y := r.URL.Query().Get("year"); y != "" {
		if v, err := strconv.Atoi(y); err == nil {
			year = v
		}
	}
	if m := r.URL.Query().Get("month"); m != "" {
		if v, err := strconv.Atoi(m); err == nil && v >= 1 && v <= 12 {
			month = v
		}
	}
	return year, month
}

func buildDayRows(year, month int, shiftsMap map[string]map[int][]models.Shift) []ShiftDayRow {
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	days := time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
	rows := make([]ShiftDayRow, days)
	for i := 0; i < days; i++ {
		d := first.AddDate(0, 0, i)
		date := d.Format("2006-01-02")
		rows[i] = ShiftDayRow{
			Date:       date,
			DayNum:     i + 1,
			Weekday:    italianWeekday(d.Weekday()),
			BaseShifts: shiftsMap[date],
		}
	}
	return rows
}

func italianMonth(m int) string {
	months := []string{"", "Gennaio", "Febbraio", "Marzo", "Aprile",
		"Maggio", "Giugno", "Luglio", "Agosto",
		"Settembre", "Ottobre", "Novembre", "Dicembre"}
	if m >= 1 && m <= 12 {
		return months[m]
	}
	return ""
}

func italianWeekday(d time.Weekday) string {
	days := map[time.Weekday]string{
		time.Monday: "Lun", time.Tuesday: "Mar", time.Wednesday: "Mer",
		time.Thursday: "Gio", time.Friday: "Ven",
		time.Saturday: "Sab", time.Sunday: "Dom",
	}
	return days[d]
}
