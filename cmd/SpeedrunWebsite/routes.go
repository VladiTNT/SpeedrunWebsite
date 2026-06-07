package main

import (
	"net/http"

	"github.com/VladiTNT/SpeedrunWebsite/handlers"
)

func (a *App) RegisterRoutes(router *http.ServeMux) {
	// Static assets handler
	router.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./web/assets"))))

	// API
	router.HandleFunc("GET /", a.CatchErr(handlers.HomePage(a.Tmpl)))
}
