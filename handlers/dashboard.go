package handlers

import (
	"banchina/models"
	"net/http"
)

// AdminDashboard mostra la dashboard per l'admin
func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	// prendi il cookie di sessione
	cookie, _ := r.Cookie("session")

	// recupera l'utente dal DB
	user, err := models.GetUserByUsername(cookie.Value)
	if err != nil {
		http.Error(w, "Utente non trovato", http.StatusInternalServerError)
		return
	}

	// renderizza template dashboard
	Render(w, "dashboard.html", map[string]string{
		"Title":    "Dashboard",
		"FullName": user.FullName,
	})
}
