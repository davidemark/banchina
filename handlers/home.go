package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"net/http"
	"time"
)

func HomePage(w http.ResponseWriter, r *http.Request) {
	u, ok := r.Context().Value(middlewares.UserKey).(*models.User)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	now := time.Now()
	year, month := now.Year(), int(now.Month())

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

	Render(w, r, "home.html", models.PageData{
		Title: "Home",
		Data: struct {
			Year    int
			Month   int
			Groups  interface{}
			Vessels []models.Vessel
		}{year, month, groups, vessels},
	})
}

func ChangePasswordPage(w http.ResponseWriter, r *http.Request) {
	Render(w, r, "change_password.html", models.PageData{
		Title: "Cambia password",
		Data:  map[string]string{"Error": "", "Success": ""},
	})
}

func ChangePasswordPost(w http.ResponseWriter, r *http.Request) {
	u, ok := r.Context().Value(middlewares.UserKey).(*models.User)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	current := r.FormValue("current_password")
	newPw := r.FormValue("new_password")
	confirm := r.FormValue("confirm_password")

	if err := models.CheckPassword(u.PasswordHash, current); err != nil {
		renderPasswordForm(w, r, "Password attuale non corretta.")
		return
	}
	if newPw != confirm {
		renderPasswordForm(w, r, "Le password non coincidono.")
		return
	}
	if len(newPw) < 6 {
		renderPasswordForm(w, r, "La password deve essere di almeno 6 caratteri.")
		return
	}
	if err := models.UpdateUserPassword(u.ID, newPw); err != nil {
		renderPasswordForm(w, r, "Errore durante il salvataggio.")
		return
	}
	renderPasswordForm(w, r, "")
}

func renderPasswordForm(w http.ResponseWriter, r *http.Request, errMsg string) {
	RenderPartial(w, "partials/password_form.html", map[string]string{
		"Error": errMsg,
		"Success": func() string {
			if errMsg == "" {
				return "Password aggiornata con successo."
			}
			return ""
		}(),
	})
}
