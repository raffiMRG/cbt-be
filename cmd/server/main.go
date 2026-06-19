package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"cbt-be/internal/config"
	"cbt-be/internal/database"
	"cbt-be/internal/httpapi"
	"cbt-be/internal/store"
)

func main() {
	cfg := config.Load()
	var repo store.Repository
	switch strings.ToLower(cfg.DatabaseDriver) {
	case "mysql":
		db, err := database.OpenMySQL(cfg.DatabaseDSN)
		if err != nil {
			log.Fatalf("open mysql database: %v", err)
		}
		defer db.Close()
		repo = store.NewMySQLStore(db)
	default:
		repo = store.NewMemoryStore()
	}
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewRouter(repo, cfg),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("cbt-be listening on http://localhost:%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
