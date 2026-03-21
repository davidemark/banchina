package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"banchina/telegram"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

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

	now := time.Now()
	years := []int{now.Year() - 1, now.Year(), now.Year() + 1}

	Render(w, r, "service_sheets.html", models.PageData{
		Title: "Schede di servizio",
		Data: SheetsPageData{
			Sheets:     sheets,
			SheetTypes: types,
			Bases:      bases,
			Years:      years,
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

	vesselType := models.VesselTypeForSheet(sheet.TypeName)
	var vessels []models.Vessel
	if vesselType != "" {
		vessels, _ = models.GetVesselsByType(vesselType)
	} else {
		vessels, _ = models.GetAllVessels()
	}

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

	crossing, err := models.GetCrossingByID(crossingID)
	if err != nil {
		http.Error(w, "corsa non trovata", 404)
		return
	}

	if u.Role == "admin" {
		entryUserID := parseOptionalInt(r.FormValue("user_id"))

		if confirmed && moorings == 1 && notes == "" {
			notes = "Tutto OK come da programma"
		}
		if confirmed && moorings > 1 && notes == "" {
			http.Error(w, "inserire le note — numero ormeggi maggiore di 1", 400)
			return
		}

		entries, _ := models.GetEntriesForSheet(crossing.SheetID)
		key := fmt.Sprintf("%d_%s", crossingID, date)
		if entry, exists := entries[key]; exists {
			if err := models.AdminUpdateEntry(entry.ID, vesselID, entryUserID, moorings, notes, confirmed); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		} else {
			if err := models.UpsertEntry(crossingID, date, vesselID, entryUserID, moorings, notes, confirmed); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		}
	} else {
		if crossing.UserID == nil || *crossing.UserID != u.ID {
			http.Error(w, "non autorizzato", 401)
			return
		}
		today := time.Now().Format("2006-01-02")
		if date != today {
			http.Error(w, "puoi compilare solo il giorno corrente", 400)
			return
		}
		if confirmed && moorings == 1 && notes == "" {
			notes = "Tutto OK come da programma"
		}
		if confirmed && moorings > 1 && notes == "" {
			http.Error(w, "inserire le note — numero ormeggi maggiore di 1", 400)
			return
		}
		if err := models.UpsertEntry(crossingID, date, vesselID, nil, moorings, notes, confirmed); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}

	if confirmed {
		go sendTelegramNotification(crossingID, date, vesselID, moorings, notes, u)
	}

	w.WriteHeader(http.StatusOK)
}

func sendTelegramNotification(crossingID int, date string, vesselID *int,
	moorings int, notes string, u *models.User) {

	crossing, err := models.GetCrossingByID(crossingID)
	if err != nil {
		return
	}
	sheet, err := models.GetSheetByID(crossing.SheetID)
	if err != nil {
		return
	}

	vesselName := "—"
	if vesselID != nil {
		vessels, _ := models.GetAllVessels()
		for _, v := range vessels {
			if v.ID == *vesselID {
				vesselName = v.Name
				break
			}
		}
	}

	chatIDs, err := models.GetAdminChatIDs()
	if err != nil || len(chatIDs) == 0 {
		return
	}

	text := fmt.Sprintf(
		"✅ <b>Corsa confermata</b>\n\n"+
			"📋 <b>Scheda:</b> %s — %s\n"+
			"📅 <b>Data:</b> %s\n"+
			"🕐 <b>Orario:</b> %s/%s\n"+
			"⛵ <b>Mezzo:</b> %s\n"+
			"👤 <b>Ormeggiatore:</b> %s\n"+
			"🔢 <b>Ormeggi:</b> %dx\n"+
			"📝 <b>Note:</b> %s",
		sheet.BaseName, sheet.TypeName,
		date,
		crossing.ArrivalTime, crossing.DepartureTime,
		vesselName,
		u.FullName,
		moorings,
		notes,
	)

	telegram.Send(chatIDs, text)
}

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

	vessels, _ := models.GetAllVessels()

	Render(w, r, "user_sheet.html", models.PageData{
		Title: "I miei turni",
		Data: struct {
			Year    int
			Month   int
			Groups  interface{}
			Vessels []models.Vessel
		}{year, month, groups, vessels},
	})
}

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
