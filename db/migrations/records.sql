CREATE TABLE IF NOT EXISTS records (
    record_id INTEGER PRIMARY KEY AUTOINCREMENT,
    run_duration VARCHAR(30) NOT NULL,
    FOREIGN KEY (name) REFERENCES users(name),    
    FOREIGN KEY (leaderboard_id) REFERENCES leaderboards(leaderboard_id)
);