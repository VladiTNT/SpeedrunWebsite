package models

import "context"

type LeaderboardModel interface {
	Insert(ctx context.Context, l *Leaderboard) error
	GetById(ctx context.Context, id int64) (Leaderboard, error)
	GetAll(ctx context.Context) ([]Leaderboard, error)
}

var (
	query_InsertLeaderboard  = "INSERT INTO leaderboards (name, category, max_records) VALUES (?, ?, ?);"
	query_GetLeaderboardById = "SELECT * FROM leaderboards WHERE leaderboard_id = ?;"
	query_GetAllLeaderboards = "SELECT * FROM leaderboards;"
)
