package main

import (
	"log"
	"net/http"
	"strings"

	"accounting/apps/api/internal/classifier"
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

	importService := service.NewImportServiceWithClassifier(db, newImportClassifier(cfg), cfg.DeepSeekBatchSize, cfg.DeepSeekMinimumConfidence)

	server := &http.Server{
		Addr:    cfg.Address,
		Handler: httpserver.NewRouter(db, importService),
	}

	log.Fatal(server.ListenAndServe())
}

func newImportClassifier(cfg config.Config) classifier.Classifier {
	if strings.TrimSpace(cfg.DeepSeekAPIKey) == "" {
		return nil
	}

	return deepseek.New(deepseek.Config{
		APIKey:  cfg.DeepSeekAPIKey,
		BaseURL: cfg.DeepSeekBaseURL,
		Model:   cfg.DeepSeekModel,
		Timeout: cfg.DeepSeekTimeout,
	})
}
