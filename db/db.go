package db

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init() {
	var err error
	DB, err = sql.Open("sqlite3", "./bullshit.db")
	if err != nil {
		log.Fatal("Could not open database: ", err)
	}

	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			player TEXT NOT NULL,
			joined_at DATETIME NOT NULL,
			left_at DATETIME,
			duration_seconds INTEGER
		);
	`)
	if err != nil {
		log.Fatal("Could not create sessions table", err)
	}

	log.Println("Database initialized")
}

func PlayerJoined(player string) error {
	_, err := DB.Exec(
		`INSERT INTO sessions (player, joined_at) VALUES (?, ?)`,
		player, time.Now().UTC(),
	)
	return err
}

func PlayerLeft(player string) error {
	var id int
	var joinedAt time.Time
	
	err := DB.QueryRow(
		`SELECT id, joined_at FROM sessions WHERE player = ? AND left_at IS NULL ORDER BY joined_at DESC LIMIT 1`,
		player,
	).Scan(&id, &joinedAt)
	if err != nil {
		return err
	}

	leftAt := time.Now().UTC()
	duration := int(leftAt.Sub(joinedAt).Seconds())

	_, err = DB.Exec(
		`UPDATE sessions SET left_at = ?, duration_seconds = ? WHERE id = ?`,
		leftAt, duration, id,
	)
	return err
}

type PlayerStats struct {
	Player 			string
	TotalSeconds 	int
	Sessions   		int
}

func GetLeaderboard() ([]PlayerStats, error) {
	rows, err := DB.Query(`
		SELECT player, SUM(duration_seconds), COUNT(*)
		FROM sessions
		WHERE duration_seconds IS NOT NULL
		GROUP BY player
		ORDER BY SUM(duration_seconds) DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []PlayerStats
	for rows.Next() {
		var s PlayerStats
		if err := rows.Scan(&s.Player, &s.TotalSeconds, &s.Sessions); err != nil {
			continue
		}
		stats = append(stats, s)
	}

	return stats, nil
}
