package main

import (
	"net/http"

	"github.com/VladiTNT/SpeedrunWebsite/handlers"
)

func (a *App) CatchErr(h handlers.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			a.Logger.Error(err.Error())
		}
	}
}
