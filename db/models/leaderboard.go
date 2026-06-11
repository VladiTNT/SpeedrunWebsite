package models

import (
	"context"
	"database/sql"
)

type Leaderboard struct {
	Id         int64
	Name       string
	Category   string
	MaxRecords int
}

type LeaderboardStore struct {
	DB *sql.DB
}

func (ls *LeaderboardStore) Insert(ctx context.Context, l *Leaderboard) error

func (ls *LeaderboardStore) GetById(ctx context.Context, id int64) (Leaderboard, error)

func (ls *LeaderboardStore) GetAll(ctx context.Context) ([]Leaderboard, error)
