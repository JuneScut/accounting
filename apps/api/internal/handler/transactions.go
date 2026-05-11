package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
	"accounting/apps/api/internal/respond"
	"accounting/apps/api/internal/service"
)

type TransactionHandler struct {
	service     *service.TransactionService
	authService *service.AuthService
}

func NewTransactionHandler(db *sql.DB) *TransactionHandler {
	repo := sqlite.NewTransactionRepository(db)
	return &TransactionHandler{
		service:     service.NewTransactionService(repo),
		authService: service.NewAuthService(sqlite.NewAuthRepository(db)),
	}
}

func (h *TransactionHandler) HandleCollection(w http.ResponseWriter, r *http.Request) {
	userID, err := requireCurrentUser(r, h.authService)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	switch r.Method {
	case http.MethodGet:
		transactions, err := h.service.List(r.Context(), userID, r.URL.Query().Get("type"))
		if err != nil {
			respond.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		respond.JSON(w, http.StatusOK, transactions)
	case http.MethodPost:
		var input domain.Transaction
		if err := respond.Decode(r, &input); err != nil {
			respond.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		transaction, err := h.service.Create(r.Context(), userID, input)
		if err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		respond.JSON(w, http.StatusCreated, transaction)
	default:
		http.NotFound(w, r)
	}
}

func (h *TransactionHandler) HandleItem(w http.ResponseWriter, r *http.Request) {
	userID, authErr := requireCurrentUser(r, h.authService)
	if authErr != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseID(r.URL.Path, "/api/transactions/")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		transaction, err := h.service.Get(r.Context(), userID, id)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, sql.ErrNoRows) {
				status = http.StatusNotFound
			}
			respond.Error(w, status, err.Error())
			return
		}
		respond.JSON(w, http.StatusOK, transaction)
	case http.MethodPatch:
		var input domain.Transaction
		if err := respond.Decode(r, &input); err != nil {
			respond.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		transaction, err := h.service.Update(r.Context(), userID, id, input)
		if err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		respond.JSON(w, http.StatusOK, transaction)
	case http.MethodDelete:
		if err := h.service.Delete(r.Context(), userID, id); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, sql.ErrNoRows) {
				status = http.StatusNotFound
			}
			respond.Error(w, status, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func parseID(path, prefix string) (int64, error) {
	id := strings.TrimPrefix(path, prefix)
	return strconv.ParseInt(id, 10, 64)
}
