CREATE TABLE IF NOT EXISTS leaderboards (
    leaderboard_id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(100) NOT NULL,
    category VARCHAR(100) NOT NULL,
    max_records INTEGER,
);