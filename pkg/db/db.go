package db

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var database *sql.DB

const schema = "CREATE TABLE IF NOT EXISTS scheduler (" +
	"id INTEGER PRIMARY KEY AUTOINCREMENT," +
	"date CHAR(8) NOT NULL DEFAULT ''," +
	"title VARCHAR(256) NOT NULL DEFAULT ''," +
	"comment TEXT NOT NULL DEFAULT ''," +
	"repeat VARCHAR(128) NOT NULL DEFAULT ''" +
	");" +
	"CREATE INDEX IF NOT EXISTS scheduler_date_idx ON scheduler(date);"

// Init opens the SQLite database and creates the schema when needed.
func Init(dbFile string) error {
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	dir := filepath.Dir(dbFile)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	conn, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	conn.SetMaxOpenConns(1)

	if err = conn.Ping(); err != nil {
		_ = conn.Close()
		return err
	}
	if _, err = conn.Exec(schema); err != nil {
		_ = conn.Close()
		return err
	}

	if database != nil {
		_ = database.Close()
	}
	database = conn
	return nil
}

// Close closes the database connection.
func Close() error {
	if database == nil {
		return nil
	}
	err := database.Close()
	database = nil
	return err
}

func getDB() (*sql.DB, error) {
	if database == nil {
		return nil, errors.New("database is not initialized")
	}
	return database, nil
}
