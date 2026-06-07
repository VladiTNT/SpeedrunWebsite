package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/VladiTNT/SpeedrunWebsite/config"
)

func main() {
	cfg := config.Default()
	app := NewApp(cfg)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := app.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error shutting down server: %v\n", err)
		os.Exit(1)
	}
}
