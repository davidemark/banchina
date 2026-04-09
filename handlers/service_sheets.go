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
	Sheets       []models.ServiceSheet
	SheetTypes   []models.ServiceSheetType
	Bases        []models.Base
	Years        []int
	CurrentYear  int
	CurrentMonth int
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
			Sheets:       sheets,
			SheetTypes:   types,
			Bases:        bases,
			Years:        years,
			CurrentYear:  now.Year(),
			CurrentMonth: int(now.Month()),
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

	allSheets, _ := models.GetAllSheets()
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
		Sheets:    allSheets,
	})
}

func CrossingCreate(w http.ResponseWriter, r *http.Request) {
	sheetID, _ := strconv.Atoi(r.FormValue("sheet_id"))
	vesselID := parseOptionalInt(r.FormValue("default_vessel_id"))

	err := models.CreateCrossing(
		sheetID,
		r.FormValue("arrival_time"),
		r.FormValue("departure_time"),
		vesselID,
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

func CrossingCopy(w http.ResponseWriter, r *http.Request) {
	fromSheetID, _ := strconv.Atoi(r.FormValue("from_sheet_id"))
	toSheetID, _ := strconv.Atoi(r.FormValue("to_sheet_id"))

	if fromSheetID == 0 || toSheetID == 0 || fromSheetID == toSheetID {
		http.Error(w, "schede non valide", 400)
		return
	}
	if err := models.CopyCrossingsToSheet(fromSheetID, toSheetID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	http.Redirect(w, r, "/admin/schede/dettaglio?id="+strconv.Itoa(toSheetID), http.StatusSeeOther)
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
	cancelled := r.FormValue("cancelled") == "1"

	if cancelled {
		moorings = 0
		confirmed = true
		if notes == "" {
			notes = "Corsa annullata"
		}
	}

	crossing, err := models.GetCrossingByID(crossingID)
	if err != nil {
		http.Error(w, "corsa non trovata", 404)
		return
	}

	userID := &u.ID

	// ormeggiatore effettivo per notifica telegram
	notifyUserID := u.ID

	if u.Role == "admin" {
		if overrideUserID := parseOptionalInt(r.FormValue("user_id")); overrideUserID != nil {
			userID = overrideUserID
			notifyUserID = *overrideUserID
		}
		if confirmed && !cancelled && moorings == 1 && notes == "" {
			notes = "Tutto OK come da programma"
		}
		if confirmed && !cancelled && moorings > 1 && notes == "" {
			http.Error(w, "inserire le note — numero ormeggi maggiore di 1", 400)
			return
		}

		entries, _ := models.GetEntriesForSheet(crossing.SheetID)
		key := fmt.Sprintf("%d_%s", crossingID, date)
		if entry, exists := entries[key]; exists {
			if err := models.AdminUpdateEntry(entry.ID, vesselID, userID,
				moorings, notes, confirmed, cancelled); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		} else {
			if err := models.UpsertEntry(crossingID, date, vesselID, userID,
				moorings, notes, confirmed, cancelled); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		}
	} else {
		today := time.Now().Format("2006-01-02")
		if date != today {
			http.Error(w, "puoi compilare solo il giorno corrente", 400)
			return
		}
		if confirmed && !cancelled && moorings == 1 && notes == "" {
			notes = "Tutto OK come da programma"
		}
		if confirmed && !cancelled && moorings > 1 && notes == "" {
			http.Error(w, "inserire le note — numero ormeggi maggiore di 1", 400)
			return
		}
		if err := models.UpsertEntry(crossingID, date, vesselID, userID,
			moorings, notes, confirmed, cancelled); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}

	if confirmed {
		go sendTelegramNotification(crossingID, date, vesselID, moorings, notes, cancelled, u, notifyUserID)
	}

	w.WriteHeader(http.StatusOK)
}

func sendTelegramNotification(crossingID int, date string, vesselID *int,
	moorings int, notes string, cancelled bool, u *models.User, notifyUserID int) {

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

	// nome ormeggiatore effettivo
	ormeggiatoreName := u.FullName
	if notifyUserID != u.ID {
		allUsers, _ := models.GetAllUsers()
		for _, usr := range allUsers {
			if usr.ID == notifyUserID {
				ormeggiatoreName = usr.FullName
				break
			}
		}
	}

	chatIDs, err := models.GetAdminChatIDs()
	if err != nil || len(chatIDs) == 0 {
		return
	}

	emoji := "✅"
	status := "Corsa confermata"
	if cancelled {
		emoji = "❌"
		status = "Corsa annullata"
	}

	text := fmt.Sprintf(
		"%s <b>%s</b>\n\n"+
			"📋 <b>Scheda:</b> %s — %s\n"+
			"📅 <b>Data:</b> %s\n"+
			"🕐 <b>Orario:</b> %s/%s\n"+
			"⛵ <b>Mezzo:</b> %s\n"+
			"👤 <b>Ormeggiatore:</b> %s\n"+
			"🔢 <b>Ormeggi:</b> %dx\n"+
			"📝 <b>Note:</b> %s",
		emoji, status,
		sheet.BaseName, sheet.TypeName,
		date,
		crossing.ArrivalTime, crossing.DepartureTime,
		vesselName,
		ormeggiatoreName,
		moorings,
		notes,
	)

	telegram.Send(chatIDs, text)
}

func UserSheetPage(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	sheets, err := models.GetSheetsByMonth(year, month)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	Render(w, r, "user_sheet.html", models.PageData{
		Title: "I miei turni",
		Data: struct {
			Year   int
			Month  int
			Sheets []models.ServiceSheet
		}{year, month, sheets},
	})
}

func UserSheetDetail(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id == 0 {
		http.Error(w, "id mancante o non valido", 400)
		return
	}

	sheet, err := models.GetSheetByID(id)
	if err != nil {
		http.Error(w, "scheda non trovata", 404)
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

	RenderTyped(w, r, "user_sheet_detail.html", models.SheetDetailPageData{
		Title:     sheet.BaseName + " — " + sheet.TypeName,
		User:      u,
		Sheet:     sheet,
		Crossings: crossings,
		Rows:      rows,
		Vessels:   vessels,
		Users:     users,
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
