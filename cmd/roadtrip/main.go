package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"roadtrip/internal/httpapi"
	"roadtrip/internal/storage"
)

func main() {
	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "/var/lib/roadtrip/roadtrip.db"
	}
	database, err := storage.Open(context.Background(), databasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	publicOrigin := os.Getenv("PUBLIC_ORIGIN")
	if publicOrigin == "" {
		domain := os.Getenv("PUBLIC_DOMAIN")
		if domain == "" {
			domain = "localhost"
		}
		publicOrigin = "https://" + strings.TrimSpace(domain)
	}
	server := &http.Server{
		Addr:              ":8080",
		Handler:           httpapi.NewAppHandler(database, os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"), publicOrigin),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Roadtrip API listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}
