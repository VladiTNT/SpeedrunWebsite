package main

import (
	"html/template"
	"time"
)

var FuncMap = template.FuncMap{
	"fTime": func(t time.Time) string {
		return t.Format(time.RFC822)
	},
}
