package handlers

import (
	"banchina/db"
	"banchina/middlewares"
	"banchina/models"
	"net/http"
	"strconv"
)

func UsersPage(w http.ResponseWriter, r *http.Request) {
	users, err := models.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	Render(w, r, "users.html", models.PageData{
		Title: "Utenti",
		Data:  users,
	})
}

func UserCreate(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	fullName := r.FormValue("full_name")
	role := r.FormValue("role")
	password := r.FormValue("password")

	if username == "" || password == "" || role == "" {
		http.Error(w, "campi obbligatori mancanti", 400)
		return
	}
	if err := models.CreateUser(username, fullName, role, password); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderUserTable(w, r)
}

func UserUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	username := r.FormValue("username")
	fullName := r.FormValue("full_name")
	role := r.FormValue("role")
	active := r.FormValue("active") == "1"
	telegramChatID := r.FormValue("telegram_chat_id")

	if err := models.UpdateUser(id, username, fullName, role, active, telegramChatID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if pw := r.FormValue("password"); pw != "" {
		if err := models.UpdateUserPassword(id, pw); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
	}
	renderUserTable(w, r)
}

func UserDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	if u := currentUser(r); u != nil && u.ID == id {
		http.Error(w, "non puoi eliminare il tuo account", 400)
		return
	}
	if err := models.DeleteUser(id); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderUserTable(w, r)
}

func UserResetPassword(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "id non valido", 400)
		return
	}
	var username string
	if err := db.DB.QueryRow(`SELECT username FROM users WHERE id = ?`, id).Scan(&username); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := models.UpdateUserPassword(id, username); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	renderUserTable(w, r)
}

func renderUserTable(w http.ResponseWriter, r *http.Request) {
	users, err := models.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	RenderPartial(w, "partials/user_table.html", users)
}

func currentUser(r *http.Request) *models.User {
	if u, ok := r.Context().Value(middlewares.UserKey).(*models.User); ok {
		return u
	}
	return nil
}
