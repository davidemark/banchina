package main

import (
	"banchina/db"
	"banchina/handlers"
	"banchina/middlewares"
	"log"
	"net/http"
)

func main() {
	db.Init()

	mux := http.NewServeMux()

	// rotte pubbliche
	mux.HandleFunc("/login", handlers.LoginPage)
	mux.HandleFunc("/login/post", handlers.LoginPost)
	mux.HandleFunc("/logout", handlers.Logout)

	// rotte protette
	mux.HandleFunc("/dashboard", middlewares.RequireAdmin(handlers.DashboardPage))

	// users — specifiche prima, poi la base
	mux.HandleFunc("/admin/users/create", middlewares.RequireAdmin(handlers.UserCreate))
	mux.HandleFunc("/admin/users/update", middlewares.RequireAdmin(handlers.UserUpdate))
	mux.HandleFunc("/admin/users/delete", middlewares.RequireAdmin(handlers.UserDelete))
	mux.HandleFunc("/admin/users", middlewares.RequireAdmin(handlers.UsersPage))

	// mezzi
	mux.HandleFunc("/admin/mezzi/create", middlewares.RequireAdmin(handlers.VesselCreate))
	mux.HandleFunc("/admin/mezzi/update", middlewares.RequireAdmin(handlers.VesselUpdate))
	mux.HandleFunc("/admin/mezzi/delete", middlewares.RequireAdmin(handlers.VesselDelete))
	mux.HandleFunc("/admin/mezzi", middlewares.RequireAdmin(handlers.VesselsPage))

	// basi
	mux.HandleFunc("/admin/basi/create", middlewares.RequireAdmin(handlers.BaseCreate))
	mux.HandleFunc("/admin/basi/update", middlewares.RequireAdmin(handlers.BaseUpdate))
	mux.HandleFunc("/admin/basi/delete", middlewares.RequireAdmin(handlers.BaseDelete))
	mux.HandleFunc("/admin/basi", middlewares.RequireAdmin(handlers.BasesPage))

	mux.HandleFunc("/home", middlewares.RequireAuth(handlers.HomePage))
	mux.HandleFunc("/password/change", middlewares.RequireAuth(handlers.ChangePasswordPage))
	mux.HandleFunc("/password/change/post", middlewares.RequireAuth(handlers.ChangePasswordPost))

	// turni
	mux.HandleFunc("/admin/turni/genera", middlewares.RequireAdmin(handlers.ShiftsGenerate))
	mux.HandleFunc("/admin/turni", middlewares.RequireAdmin(handlers.ShiftsPage))
	mux.HandleFunc("/admin/turni/create", middlewares.RequireAdmin(handlers.ShiftCreate))
	mux.HandleFunc("/admin/turni/update", middlewares.RequireAdmin(handlers.ShiftUpdate))
	mux.HandleFunc("/admin/turni/delete", middlewares.RequireAdmin(handlers.ShiftDelete))

	// orari mezzi
	mux.HandleFunc("/admin/orari-mezzi/create", middlewares.RequireAdmin(handlers.VesselScheduleCreate))
	mux.HandleFunc("/admin/orari-mezzi/update", middlewares.RequireAdmin(handlers.VesselScheduleUpdate))
	mux.HandleFunc("/admin/orari-mezzi/delete", middlewares.RequireAdmin(handlers.VesselScheduleDelete))
	mux.HandleFunc("/admin/orari-mezzi", middlewares.RequireAdmin(handlers.VesselSchedulesPage))

	// turni utente
	mux.HandleFunc("/turni", middlewares.RequireAuth(handlers.UserShiftsPage))

	// static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// welcome — per ultima, cattura tutto il resto
	mux.HandleFunc("/", handlers.WelcomePage)

	log.Println("Server avviato su :8080")
	http.ListenAndServe(":8080", mux)
}
