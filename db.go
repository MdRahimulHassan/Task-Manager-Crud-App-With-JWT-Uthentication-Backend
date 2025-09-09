package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func ConnectDB(cfg Config) *sql.DB {
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to open DB:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("DB unreachable:", err)
	}

	return db
}
