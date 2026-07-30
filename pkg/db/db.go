package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

const schema = `
CREATE TABLE scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(255) NOT NULL DEFAULT "",
	comment TEXT NOT NULL DEFAULT "",
	repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX scheduler_date_idx
ON scheduler(date);
`

// Init initializes the database connection and creates the schema if the database file does not exist.
func Init(dbFile string) error {
	_, err := os.Stat(dbFile)

	install := false
	if err != nil {
		install = true
	}

	DB, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}

	if install {
		_, err = DB.Exec(schema)
		if err != nil {
			DB.Close()
			return err
		}
	}

	return nil
}

// Close closes the database connection. Safe to call even if Init was never called.
func Close() error {
	if DB == nil {
		return nil
	}
	return DB.Close()
}