package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/controller"
	"github.com/dirleiflsilva/gonotepad-praticando-arquitetura/repository"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open("sqlite3", envOrDefault("DATABASE_PATH", "notes.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	noteRepository := repository.NewSqliteRepository(db)
	if err := noteRepository.CreateSchema(context.Background()); err != nil {
		log.Fatal(err)
	}

	noteController := controller.NewNoteController(noteRepository)
	mux := http.NewServeMux()
	noteController.RegisterRoutes(mux)

	address := envOrDefault("HTTP_ADDRESS", ":8080")
	log.Printf("server listening on %s", address)
	if err := http.ListenAndServe(address, mux); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
