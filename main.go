package main

import (
	"banchina/config"
	"banchina/db"
	"banchina/handlers"
	"banchina/middlewares"
	"banchina/telegram"
	"log"
	"net/http"
)

func main() {
	config.Load()
	db.Init()
	telegram.Init()

	mux := http.NewServeMux()

	mux.HandleFunc("/login", handlers.LoginPage)
	mux.HandleFunc("/login/post", handlers.LoginPost)
	mux.HandleFunc("/logout", handlers.Logout)

	mux.HandleFunc("/dashboard", middlewares.RequireAdmin(handlers.DashboardPage))
	mux.HandleFunc("/home", middlewares.RequireAuth(handlers.HomePage))

	mux.HandleFunc("/password/change", middlewares.RequireAuth(handlers.ChangePasswordPage))
	mux.HandleFunc("/password/change/post", middlewares.RequireAuth(handlers.ChangePasswordPost))

	mux.HandleFunc("/admin/users/reset-password", middlewares.RequireAdmin(handlers.UserResetPassword))
	mux.HandleFunc("/admin/users/create", middlewares.RequireAdmin(handlers.UserCreate))
	mux.HandleFunc("/admin/users/update", middlewares.RequireAdmin(handlers.UserUpdate))
	mux.HandleFunc("/admin/users/delete", middlewares.RequireAdmin(handlers.UserDelete))
	mux.HandleFunc("/admin/users", middlewares.RequireAdmin(handlers.UsersPage))

	mux.HandleFunc("/admin/mezzi/create", middlewares.RequireAdmin(handlers.VesselCreate))
	mux.HandleFunc("/admin/mezzi/update", middlewares.RequireAdmin(handlers.VesselUpdate))
	mux.HandleFunc("/admin/mezzi/delete", middlewares.RequireAdmin(handlers.VesselDelete))
	mux.HandleFunc("/admin/mezzi", middlewares.RequireAdmin(handlers.VesselsPage))

	mux.HandleFunc("/admin/basi/create", middlewares.RequireAdmin(handlers.BaseCreate))
	mux.HandleFunc("/admin/basi/update", middlewares.RequireAdmin(handlers.BaseUpdate))
	mux.HandleFunc("/admin/basi/delete", middlewares.RequireAdmin(handlers.BaseDelete))
	mux.HandleFunc("/admin/basi", middlewares.RequireAdmin(handlers.BasesPage))

	mux.HandleFunc("/admin/schede/corse/copia", middlewares.RequireAdmin(handlers.CrossingCopy))
	mux.HandleFunc("/admin/schede/corse/create", middlewares.RequireAdmin(handlers.CrossingCreate))
	mux.HandleFunc("/admin/schede/corse/delete", middlewares.RequireAdmin(handlers.CrossingDelete))
	mux.HandleFunc("/admin/schede/dettaglio", middlewares.RequireAdmin(handlers.ServiceSheetDetail))
	mux.HandleFunc("/admin/schede/create", middlewares.RequireAdmin(handlers.ServiceSheetCreate))
	mux.HandleFunc("/admin/schede/delete", middlewares.RequireAdmin(handlers.ServiceSheetDelete))
	mux.HandleFunc("/admin/schede", middlewares.RequireAdmin(handlers.ServiceSheetsPage))

	mux.HandleFunc("/admin/statistiche", middlewares.RequireAdmin(handlers.StatsPage))

	mux.HandleFunc("/turni/scheda", middlewares.RequireAuth(handlers.UserSheetDetail))
	mux.HandleFunc("/turni/entry", middlewares.RequireAuth(handlers.EntryUpsert))
	mux.HandleFunc("/turni", middlewares.RequireAuth(handlers.UserSheetPage))

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", handlers.WelcomePage)

	log.Println("Server avviato su : " + config.App.Port)
	http.ListenAndServe(":"+config.App.Port, mux)
}
