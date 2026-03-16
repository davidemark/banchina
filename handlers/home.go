package handlers

import (
	"banchina/middlewares"
	"banchina/models"
	"net/http"
)

func HomePage(w http.ResponseWriter, r *http.Request) {
	Render(w, r, "home.html", models.PageData{Title: "Home"})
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

	// verifica password attuale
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
