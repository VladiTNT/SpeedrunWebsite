package db

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/VladiTNT/SpeedrunWebsite/config"
	"github.com/VladiTNT/SpeedrunWebsite/db/models"
	_ "modernc.org/sqlite"
)

type Service struct {
	DB           *sql.DB
	Users        models.UserStore
	Leaderboards models.LeaderboardStore
	Records      models.RecordStore
}

func NewService(config *config.Config) *Service {
	db, err := sql.Open("sqlite", config.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to database: %v\n", err)
		os.Exit(1)
	}

	if err := migrate(db); err != nil {
		fmt.Fprintf(os.Stderr, "Error migrating database: %v\n", err)
		os.Exit(1)
	}

	return &Service{
		DB:           db,
		Users:        models.UserStore{DB: db},
		Leaderboards: models.LeaderboardStore{DB: db},
		Records:      models.RecordStore{DB: db},
	}
}
