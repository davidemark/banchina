package handlers

import (
	"banchina/models"
	"net/http"
)

func WelcomePage(w http.ResponseWriter, r *http.Request) {
	Render(w, r, "welcome.html", models.PageData{Title: "Benvenuto"})
}
