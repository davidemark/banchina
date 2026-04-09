package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"net/http"
	"time"
)

func HomePage(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	year, month := now.Year(), int(now.Month())

	sheets, err := models.GetSheetsByMonth(year, month)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	type sheetGroup struct {
		Sheet     *models.ServiceSheet
		Crossings []models.Crossing
		Rows      []models.SheetRow
	}
	var groups []sheetGroup

	for i := range sheets {
		s := &sheets[i]
		crossings, _ := models.GetCrossingsBySheet(s.ID)
		entries, _ := models.GetEntriesForSheet(s.ID)
		rows := models.BuildSheetRows(s, crossings, entries)
		groups = append(groups, sheetGroup{s, crossings, rows})
	}

	vessels, _ := models.GetAllVessels()
	users, _ := models.GetAllUsers()

	Render(w, r, "home.html", models.PageData{
		Title: "Home",
		Data: struct {
			Year    int
			Month   int
			Groups  interface{}
			Vessels []models.Vessel
			Users   []models.User
		}{year, month, groups, vessels, users},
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
