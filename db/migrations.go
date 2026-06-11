package db

import (
	"database/sql"
	_ "embed"
)

//go:embed migrations/users.sql
var users string

//go:embed migrations/leaderboards.sql
var leaderboards string

//go:embed migrations/records.sql
var records string

func migrate(db *sql.DB) error {
	migrations := []string{users, leaderboards, records}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return err
		}
	}

	return nil
}
