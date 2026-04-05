package db

import (
	"database/sql"
	"log"
	"os"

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
		db      *sql.DB
		install bool
	)

func InitDB(dbFile string) (*sql.DB, error) {

	_, err := os.Stat(dbFile)

	if err != nil {
		install = true
	}

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		log.Println("database isn't open")
		return nil, err
	}

	if install {
		_, err := db.Exec(schema)
		if err != nil {
			log.Println("table isn't exec")
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func GetDB() *sql.DB {
	return db
}

func CloseDB() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
