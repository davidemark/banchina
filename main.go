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

	// rotte pubbliche
	mux.HandleFunc("/", handlers.WelcomePage)
	mux.HandleFunc("/login", handlers.LoginPage)
	mux.HandleFunc("/login/post", handlers.LoginPost)
	mux.HandleFunc("/logout", handlers.Logout)

	// rotte protette admin
	mux.HandleFunc("/admin/users",
		middlewares.RequireAdmin(handlers.UsersPage),
	)

	mux.Handle("/static/",
		http.StripPrefix("/static/", http.FileServer(http.Dir("static"))),
	)

	log.Println("Server avviato su :8080")
	http.ListenAndServe(":8080", mux)
}
