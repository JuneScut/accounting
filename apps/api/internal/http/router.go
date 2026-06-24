package httpserver

import (
	"database/sql"
	"net/http"
	"strings"

	"accounting/apps/api/internal/handler"
	"accounting/apps/api/internal/respond"
	"accounting/apps/api/internal/service"
)

func NewRouter(db *sql.DB, importServices ...*service.ImportService) http.Handler {
	mux := http.NewServeMux()
	var importService *service.ImportService
	if len(importServices) > 0 {
		importService = importServices[0]
	}

	categoryHandler := handler.NewCategoryHandler(db)
	transactionHandler := handler.NewTransactionHandler(db)
	importHandler := handler.NewImportHandler(db, importService)
	authHandler := handler.NewAuthHandler(db)

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		respond.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/auth/register", authHandler.HandleRegister)
	mux.HandleFunc("/api/auth/login", authHandler.HandleLogin)
	mux.HandleFunc("/api/auth/me", authHandler.HandleMe)
	mux.HandleFunc("/api/auth/logout", authHandler.HandleLogout)
	mux.HandleFunc("/api/categories", categoryHandler.HandleCollection)
	mux.HandleFunc("/api/categories/", categoryHandler.HandleItem)
	mux.HandleFunc("/api/transactions", transactionHandler.HandleCollection)
	mux.HandleFunc("/api/transactions/", transactionHandler.HandleItem)
	mux.HandleFunc("/api/imports/pdf", importHandler.HandlePDFImport)
	mux.HandleFunc("/api/imports/upload", importHandler.HandleUpload)
	mux.HandleFunc("/api/imports", importHandler.HandleCollection)
	mux.HandleFunc("/api/imports/", importHandler.HandleItem)

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowedOrigin(origin) {
			headers := w.Header()
			headers.Set("Access-Control-Allow-Origin", origin)
			headers.Add("Vary", "Origin")
			headers.Add("Vary", "Access-Control-Request-Method")
			headers.Add("Vary", "Access-Control-Request-Headers")

			if r.Method == http.MethodOptions && strings.HasPrefix(r.URL.Path, "/api/") {
				headers.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
				if requestedHeaders := r.Header.Get("Access-Control-Request-Headers"); requestedHeaders != "" {
					headers.Set("Access-Control-Allow-Headers", requestedHeaders)
				} else {
					headers.Set("Access-Control-Allow-Headers", "Content-Type")
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func allowedOrigin(origin string) bool {
	switch origin {
	case "http://localhost:3000", "http://127.0.0.1:3000":
		return true
	default:
		return false
	}
}
