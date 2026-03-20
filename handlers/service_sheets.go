package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"net/http"
	"strconv"
	"time"
)

// --- pagina lista schede ---

type SheetsPageData struct {
	Sheets     []models.ServiceSheet
	SheetTypes []models.ServiceSheetType
	Bases      []models.Base
	Years      []int
}

func ServiceSheetsPage(w http.ResponseWriter, r *http.Request) {
	sheets, _ := models.GetAllSheets()
	types, _ := models.GetAllSheetTypes()
	bases, _ := models.GetAllBases()

	// anni selezionabili: anno corrente ± 1
	now := time.Now()
	years := []int{now.Year() - 1, now.Year(), now.Year() + 1}

	Render(w, r, "service_sheets.html", models.PageData{
		Title: "Schede di servizio",
		Data: SheetsPageData{
			Sheets: sheets, SheetTypes: types,
			Bases: bases, Years: years,
		},
	})
}

func ServiceSheetCreate(w http.ResponseWriter, r *http.Request) {
	baseID, _ := strconv.Atoi(r.FormValue("base_id"))
	typeID, _ := strconv.Atoi(r.FormValue("type_id"))
	year, _ := strconv.Atoi(r.FormValue("year"))
	month, _ := strconv.Atoi(r.FormValue("month"))

	_, err := models.CreateSheet(baseID, typeID, year, month)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/schede", http.StatusSeeOther)
}

func ServiceSheetDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if err := models.DeleteSheet(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/schede", http.StatusSeeOther)
}

// --- pagina dettaglio scheda (admin) ---

type SheetDetailData struct {
	Sheet     *models.ServiceSheet
	Crossings []models.Crossing
	Rows      []models.SheetRow
	Vessels   []models.Vessel
	Users     []models.User
}

func ServiceSheetDetail(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id == 0 {
		http.Error(w, "id mancante o non valido", 400)
		return
	}
	sheet, err := models.GetSheetByID(id)
	if err != nil {
		http.Error(w, "scheda non trovata: "+err.Error(), 404)
		return
	}
	crossings, _ := models.GetCrossingsBySheet(id)
	entries, _ := models.GetEntriesForSheet(id)
	rows := models.BuildSheetRows(sheet, crossings, entries)
	vessels, _ := models.GetAllVessels()
	users, _ := models.GetAllUsers()
	u, _ := r.Context().Value(middlewares.UserKey).(*models.User)

	RenderTyped(w, r, "sheet_detail.html", models.SheetDetailPageData{
		Title:     sheet.BaseName + " — " + sheet.TypeName,
		User:      u,
		Sheet:     sheet,
		Crossings: crossings,
		Rows:      rows,
		Vessels:   vessels,
		Users:     users,
	})
}

// --- CRUD corse ---

func CrossingCreate(w http.ResponseWriter, r *http.Request) {
	sheetID, _ := strconv.Atoi(r.FormValue("sheet_id"))
	vesselID := parseOptionalInt(r.FormValue("default_vessel_id"))
	userID := parseOptionalInt(r.FormValue("user_id"))

	err := models.CreateCrossing(
		sheetID,
		r.FormValue("arrival_time"),
		r.FormValue("departure_time"),
		vesselID, userID,
		r.FormValue("mon") == "1",
		r.FormValue("tue") == "1",
		r.FormValue("wed") == "1",
		r.FormValue("thu") == "1",
		r.FormValue("fri") == "1",
		r.FormValue("sat") == "1",
		r.FormValue("sun") == "1",
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/schede/dettaglio?id="+r.FormValue("sheet_id"), http.StatusSeeOther)
}

func CrossingDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	sheetID := r.FormValue("sheet_id")
	if err := models.DeleteCrossing(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/schede/dettaglio?id="+sheetID, http.StatusSeeOther)
}

// --- entry ormeggiatore ---

func EntryUpsert(w http.ResponseWriter, r *http.Request) {
	u, ok := r.Context().Value(middlewares.UserKey).(*models.User)
	if !ok {
		http.Error(w, "non autorizzato", 401)
		return
	}

	crossingID, _ := strconv.Atoi(r.FormValue("crossing_id"))
	date := r.FormValue("date")
	vesselID := parseOptionalInt(r.FormValue("vessel_id"))
	moorings, _ := strconv.Atoi(r.FormValue("moorings"))
	notes := r.FormValue("notes")
	confirmed := r.FormValue("confirmed") == "1"

	// auto-nota se tutto ok e moorings == 1
	if confirmed && moorings == 1 && notes == "" {
		notes = "Tutto OK come da programma"
	}

	// note obbligatorie se moorings > 1
	if confirmed && moorings > 1 && notes == "" {
		http.Error(w, "note obbligatorie con più di un ormeggio", 400)
		return
	}

	// verifica che l'ormeggiatore sia assegnato a questa corsa
	crossing, err := models.GetCrossingByID(crossingID)
	if err != nil || (u.Role != "admin" && (crossing.UserID == nil || *crossing.UserID != u.ID)) {
		http.Error(w, "non autorizzato", 401)
		return
	}

	// verifica che non sia in anticipo (solo oggi)
	today := time.Now().Format("2006-01-02")
	if u.Role != "admin" && date != today {
		http.Error(w, "puoi compilare solo il giorno corrente", 400)
		return
	}

	if err := models.UpsertEntry(crossingID, date, vesselID, moorings, notes, confirmed); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	// risponde con il partial aggiornato della cella
	renderEntryCell(w, r, crossingID, date, u.Role == "admin")
}

func EntryAdminUpdate(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	vesselID := parseOptionalInt(r.FormValue("vessel_id"))
	moorings, _ := strconv.Atoi(r.FormValue("moorings"))
	notes := r.FormValue("notes")
	confirmed := r.FormValue("confirmed") == "1"

	if err := models.AdminUpdateEntry(id, vesselID, moorings, notes, confirmed); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// --- vista utente ---

func UserSheetPage(w http.ResponseWriter, r *http.Request) {
	u, ok := r.Context().Value(middlewares.UserKey).(*models.User)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	now := time.Now()
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	month, _ := strconv.Atoi(r.URL.Query().Get("month"))
	if year == 0 {
		year = now.Year()
	}
	if month == 0 {
		month = int(now.Month())
	}

	crossings, _ := models.GetCrossingsByUser(u.ID, year, month)

	// raggruppa per sheet
	sheetIDs := map[int]bool{}
	for _, c := range crossings {
		sheetIDs[c.SheetID] = true
	}

	type userSheetGroup struct {
		Sheet     *models.ServiceSheet
		Crossings []models.Crossing
		Rows      []models.SheetRow
	}
	var groups []userSheetGroup

	for sheetID := range sheetIDs {
		sheet, err := models.GetSheetByID(sheetID)
		if err != nil {
			continue
		}
		var sheetCrossings []models.Crossing
		for _, c := range crossings {
			if c.SheetID == sheetID {
				sheetCrossings = append(sheetCrossings, c)
			}
		}
		entries, _ := models.GetEntriesForSheet(sheetID)
		rows := models.BuildSheetRows(sheet, sheetCrossings, entries)
		groups = append(groups, userSheetGroup{sheet, sheetCrossings, rows})
	}

	Render(w, r, "user_sheet.html", models.PageData{
		Title: "I miei turni",
		Data: struct {
			Year   int
			Month  int
			Groups interface{}
		}{year, month, groups},
	})
}

// helpers

func parseOptionalInt(s string) *int {
	if s == "" {
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	return &n
}

func renderEntryCell(w http.ResponseWriter, r *http.Request, crossingID int, date string, isAdmin bool) {
	// per ora redirect alla pagina — in futuro partial HTMX
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}
