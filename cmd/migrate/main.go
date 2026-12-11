package main

import (
	"context"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	"roadtrip/internal/storage"
)

func main() {
	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "/var/lib/roadtrip/roadtrip.db"
	}
	db, err := storage.Open(context.Background(), databasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := goose.SetDialect("sqlite3"); err != nil {
		log.Fatalf("configure Goose SQLite dialect: %v", err)
	}
	if err := goose.UpContext(context.Background(), db, "db/migrations"); err != nil {
		log.Fatalf("apply migrations: %v", err)
	}
}
