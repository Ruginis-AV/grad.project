package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schema = `
	CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(128),
	comment TEXT,
	repeat VARCHAR(128)
	);
	CREATE INDEX repeat_date ON scheduler (date);
	`

var (
	DB      *sql.DB
	install bool
)

func InitDB(DBFile string) (*sql.DB, error) {

	dir := filepath.Dir(DBFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Printf("Failed to create directory: %v", err)
		return nil, err
	}

	_, err := os.Stat(DBFile)

	if err != nil {
		install = true
	}

	DB, err = sql.Open("sqlite", DBFile)
	if err != nil {
		log.Println("database isn't open")
		return nil, err
	}

	if install {
		_, err := DB.Exec(schema)
		if err != nil {
			log.Println("table isn't exec")
			DB.Close()
			return nil, err
		}
	}
	return DB, nil
}

func GetDB() *sql.DB {
	return DB
}

func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
