package handlers

import (
	"banchina/models"
	"net/http"
)

func UsersPage(w http.ResponseWriter, r *http.Request) {
	users, err := models.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	Render(w, "users.html", models.PageData{
		Title: "Utenti",
		Data:  users,
	})
}
