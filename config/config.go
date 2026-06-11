package config

import (
	"io"
	"log/slog"
	"os"
	"time"
)

type Config struct {
	Addr         string
	DatabaseURL  string
	ShutdownTime time.Duration

	LogWriter  io.Writer
	LogOptions *slog.HandlerOptions
}

func Default() *Config {
	return &Config{
		Addr:         ":8080",
		DatabaseURL:  "sqlite.db",
		ShutdownTime: 10 * time.Second,

		LogWriter:  os.Stdout,
		LogOptions: &slog.HandlerOptions{AddSource: false, Level: slog.LevelDebug},
	}
}
