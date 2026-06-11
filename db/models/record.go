package models

import (
	"database/sql"
	"time"
)

type Record struct {
	Id            int64
	RunDuration   time.Duration
	UserName      string
	ToLeaderboard Leaderboard
}

type RecordStore struct {
	DB *sql.DB
}
