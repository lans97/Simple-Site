package database

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

var Db *sql.DB

func InitDB(url string) error {
	db, err := sql.Open("sqlite", url)
	if err != nil {
		return err
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS users (
      user_id  INTEGER PRIMARY KEY,
      username TEXT NOT NULL UNIQUE,
      email    TEXT NOT NULL UNIQUE
		)`)

	Db = db

	return nil
}
