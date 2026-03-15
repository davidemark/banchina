package main

import (
	"banchina/db"
	"banchina/handlers"
	"banchina/middlewares"
	"log"
	"net/http"
)

func main() {
	// inizializza DB
	db.Init()

	// crea multiplexer
	mux := http.NewServeMux()

	// rotte pubbliche (login/logout)
	mux.HandleFunc("/login", handlers.LoginPage)
	mux.HandleFunc("/login/post", handlers.LoginPost)
	mux.HandleFunc("/logout", handlers.Logout)

	// rotte protette admin
	mux.HandleFunc("/admin/users",
		middlewares.RequireAdmin(handlers.UsersPage),
	)

	log.Println("Server avviato su :8080")
	http.ListenAndServe(":8080", mux)
}
