package handler

import (
	"context"
	"database/sql"
	"errors"
	"mime/multipart"
	"net/http"
	"strings"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
	"accounting/apps/api/internal/respond"
	"accounting/apps/api/internal/service"
)

type ImportHandler struct {
	service     *service.ImportService
	authService *service.AuthService
}

type commitImportBatchRequest struct {
	ItemIDs []int64 `json:"itemIds"`
}

func NewImportHandler(db *sql.DB, importServices ...*service.ImportService) *ImportHandler {
	importService := service.NewImportService(db)
	if len(importServices) > 0 && importServices[0] != nil {
		importService = importServices[0]
	}

	return &ImportHandler{
		service:     importService,
		authService: service.NewAuthService(sqlite.NewAuthRepository(db)),
	}
}

func (h *ImportHandler) HandleCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	userID, err := requireCurrentUser(r, h.authService)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	batches, err := h.service.ListBatches(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, batches)
}

func (h *ImportHandler) HandlePDFImport(w http.ResponseWriter, r *http.Request) {
	h.handleUpload(w, r, h.service.ImportCMBPDF, map[string]struct{}{
		"only pdf files are supported": {},
	})
}

func (h *ImportHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	h.handleUpload(w, r, h.service.ImportStatementFile, map[string]struct{}{
		"unsupported import file type": {},
	})
}

func (h *ImportHandler) handleUpload(
	w http.ResponseWriter,
	r *http.Request,
	importFn func(ctx context.Context, userID int64, header *multipart.FileHeader, file multipart.File) (domain.ImportBatch, error),
	badRequestMessages map[string]struct{},
) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	userID, err := requireCurrentUser(r, h.authService)
	if err != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "missing uploaded file")
		return
	}
	defer file.Close()

	batch, err := importFn(r.Context(), userID, header, file)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, sql.ErrNoRows) || err.Error() == "missing uploaded file" {
			status = http.StatusBadRequest
		}
		if _, ok := badRequestMessages[err.Error()]; ok {
			status = http.StatusBadRequest
		}
		respond.Error(w, status, err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, batch)
}

func (h *ImportHandler) HandleItem(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/imports/")
	switch {
	case strings.HasSuffix(path, "/commit"):
		h.handleCommit(w, r, strings.TrimSuffix(path, "/commit"))
	case strings.Contains(path, "/items/"):
		h.handleBatchItem(w, r, path)
	default:
		h.handleBatch(w, r, path)
	}
}

func (h *ImportHandler) handleBatch(w http.ResponseWriter, r *http.Request, rawID string) {
	userID, authErr := requireCurrentUser(r, h.authService)
	if authErr != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseID(rawID, "")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid import batch id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		batch, err := h.service.GetBatch(r.Context(), userID, id)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, sql.ErrNoRows) {
				status = http.StatusNotFound
			}
			respond.Error(w, status, err.Error())
			return
		}

		respond.JSON(w, http.StatusOK, batch)
	case http.MethodDelete:
		if err := h.service.DeleteBatch(r.Context(), userID, id); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, sql.ErrNoRows) {
				status = http.StatusNotFound
			} else if err.Error() == "only draft batches can be deleted" {
				status = http.StatusConflict
			}
			respond.Error(w, status, err.Error())
			return
		}

		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func (h *ImportHandler) handleCommit(w http.ResponseWriter, r *http.Request, rawID string) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	userID, authErr := requireCurrentUser(r, h.authService)
	if authErr != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseID(rawID, "")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid import batch id")
		return
	}

	var input commitImportBatchRequest
	if r.ContentLength > 0 {
		if err := respond.Decode(r, &input); err != nil {
			respond.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
	}

	batch, err := h.service.CommitBatch(r.Context(), userID, id, input.ItemIDs)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, sql.ErrNoRows) {
			status = http.StatusNotFound
		} else if err.Error() == "no import items selected" || err.Error() == "selected import items do not belong to batch" {
			status = http.StatusBadRequest
		}
		respond.Error(w, status, err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, batch)
}

func (h *ImportHandler) handleBatchItem(w http.ResponseWriter, r *http.Request, path string) {
	userID, authErr := requireCurrentUser(r, h.authService)
	if authErr != nil {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	parts := strings.Split(path, "/items/")
	if len(parts) != 2 {
		respond.Error(w, http.StatusBadRequest, "invalid import batch item path")
		return
	}

	batchID, err := parseID(parts[0], "")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid import batch id")
		return
	}
	itemID, err := parseID(parts[1], "")
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid import batch item id")
		return
	}

	switch r.Method {
	case http.MethodPatch:
		var input domain.ImportBatchItem
		if err := respond.Decode(r, &input); err != nil {
			respond.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
		batch, err := h.service.UpdateBatchItem(r.Context(), userID, batchID, itemID, input)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, sql.ErrNoRows) {
				status = http.StatusNotFound
			}
			respond.Error(w, status, err.Error())
			return
		}
		respond.JSON(w, http.StatusOK, batch)
	case http.MethodDelete:
		batch, err := h.service.DeleteBatchItem(r.Context(), userID, batchID, itemID)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, sql.ErrNoRows) {
				status = http.StatusNotFound
			}
			respond.Error(w, status, err.Error())
			return
		}
		respond.JSON(w, http.StatusOK, batch)
	default:
		http.NotFound(w, r)
	}
}
