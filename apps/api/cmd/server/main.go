package main

import (
	"log"
	"net/http"

	"accounting/apps/api/internal/classifier/deepseek"
	"accounting/apps/api/internal/config"
	httpserver "accounting/apps/api/internal/http"
	"accounting/apps/api/internal/repository/sqlite"
	"accounting/apps/api/internal/service"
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

	deepseekClient := deepseek.New(deepseek.Config{
		APIKey:  cfg.DeepSeekAPIKey,
		BaseURL: cfg.DeepSeekBaseURL,
		Model:   cfg.DeepSeekModel,
		Timeout: cfg.DeepSeekTimeout,
	})
	importService := service.NewImportServiceWithClassifier(db, deepseekClient, cfg.DeepSeekBatchSize, cfg.DeepSeekMinimumConfidence)

	server := &http.Server{
		Addr:    cfg.Address,
		Handler: httpserver.NewRouter(db, importService),
	}

	log.Fatal(server.ListenAndServe())
}
