package handlers

import (
	"html/template"
	"net/http"

	"github.com/VladiTNT/SpeedrunWebsite/components"
)

func HomePage(tmpl *template.Template) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		return tmpl.ExecuteTemplate(w, "HomePage", components.Page{
			Top: components.PageTop{
				Title: "Speedrun Leaderboard",
			},
			Content: map[string]any{
				"Leaderboards": nil,
			},
		})
	}
}
