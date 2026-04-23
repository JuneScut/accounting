package main

import (
	"log"
	"net/http"

	"accounting/apps/api/internal/config"
	httpserver "accounting/apps/api/internal/http"
	"accounting/apps/api/internal/repository/sqlite"
)

func main() {
	cfg := config.Load()
	db, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := sqlite.Migrate(db); err != nil {
		log.Fatal(err)
	}
	if err := sqlite.SeedDefaults(db); err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:    cfg.Address,
		Handler: httpserver.NewRouter(db),
	}

	log.Fatal(server.ListenAndServe())
}
