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

	// rotte protette
	mux.HandleFunc("/dashboard",
		middlewares.RequireAdmin(handlers.DashboardPage),
	)

	// rotte protette admin
	mux.HandleFunc("/admin/users",
		middlewares.RequireAdmin(handlers.UsersPage),
	)
	mux.HandleFunc("/admin/mezzi", middlewares.RequireAdmin(handlers.VesselsPage))
	mux.HandleFunc("/admin/mezzi/create", middlewares.RequireAdmin(handlers.VesselCreate))
	mux.HandleFunc("/admin/mezzi/update", middlewares.RequireAdmin(handlers.VesselUpdate))
	mux.HandleFunc("/admin/mezzi/delete", middlewares.RequireAdmin(handlers.VesselDelete))

	mux.HandleFunc("/admin/basi", middlewares.RequireAdmin(handlers.BasesPage))
	mux.HandleFunc("/admin/basi/create", middlewares.RequireAdmin(handlers.BaseCreate))
	mux.HandleFunc("/admin/basi/update", middlewares.RequireAdmin(handlers.BaseUpdate))
	mux.HandleFunc("/admin/basi/delete", middlewares.RequireAdmin(handlers.BaseDelete))

	mux.Handle("/static/",
		http.StripPrefix("/static/", http.FileServer(http.Dir("static"))),
	)

	log.Println("Server avviato su :8080")
	http.ListenAndServe(":8080", mux)
}
