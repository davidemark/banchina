package handlers

import (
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
	bases, err := models.GetAllBases()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	Render(w, r, "users.html", models.PageData{
		Title: "Utenti",
		Data: struct {
			Users []models.User
			Bases []models.Base
		}{users, bases},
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

	var defaultBaseID *int
	if v := r.FormValue("default_base_id"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			defaultBaseID = &n
		}
	}

	if err := models.CreateUser(username, fullName, role, password, defaultBaseID); err != nil {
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

	var defaultBaseID *int
	if v := r.FormValue("default_base_id"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			defaultBaseID = &n
		}
	}

	if err := models.UpdateUser(id, username, fullName, role, active, defaultBaseID); err != nil {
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

	// impedisci di eliminare se stesso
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

func renderUserTable(w http.ResponseWriter, r *http.Request) {
	users, err := models.GetAllUsers()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	bases, err := models.GetAllBases()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	RenderPartial(w, "partials/user_table.html", struct {
		Users []models.User
		Bases []models.Base
	}{users, bases})
}

// currentUser legge l'utente loggato dal context
func currentUser(r *http.Request) *models.User {
	if u, ok := r.Context().Value(middlewares.UserKey).(*models.User); ok {
		return u
	}
	return nil
}
