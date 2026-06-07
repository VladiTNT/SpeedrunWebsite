package main

import (
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/VladiTNT/SpeedrunWebsite/config"
)

type App struct {
	Config *config.Config
	Logger *slog.Logger
	Tmpl   *template.Template
}

func NewApp(config *config.Config) *App {
	return &App{
		Config: config,
		Logger: slog.New(slog.NewTextHandler(config.LogWriter, config.LogOptions)),
		Tmpl:   template.Must(template.New("").Funcs(FuncMap).ParseGlob("./web/pages/*.html")),
	}
}

func (a *App) Run(ctx context.Context) error {
	// Making server handler
	router := http.NewServeMux()
	a.RegisterRoutes(router)

	// HTTP server configuration
	srv := &http.Server{
		Addr:    a.Config.Addr,
		Handler: router,
	}

	// Run the server in a different goroutine
	go func() {
		fmt.Printf("SpeedrunWebsite HTTP Server starting on port %s\n", srv.Addr)
		if err := srv.ListenAndServe(); err != http.ErrServerClosed && err != nil {
			panic(err)
		}
	}()

	// Wait for context to cancel
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.Config.ShutdownTime)
	defer cancel()

	// Shutdown logic
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	fmt.Println("SpeedrunWebsite HTTP Server exiting...")

	return nil
}
