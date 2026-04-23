package handler

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"accounting/apps/api/internal/domain"
	"accounting/apps/api/internal/repository/sqlite"
	"accounting/apps/api/internal/respond"
	"accounting/apps/api/internal/service"
)

type CategoryHandler struct {
	service *service.CategoryService
}

func NewCategoryHandler(db *sql.DB) *CategoryHandler {
	repo := sqlite.NewCategoryRepository(db)
	return &CategoryHandler{service: service.NewCategoryService(repo)}
}

func (h *CategoryHandler) HandleCollection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		categories, err := h.service.List(r.Context())
		if err != nil {
			respond.Error(w, http.StatusInternalServerError, err.Error())
			return
		}
		respond.JSON(w, http.StatusOK, categories)
	case http.MethodPost:
		var input domain.Category
		if err := respond.Decode(r, &input); err != nil {
			respond.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}

		category, err := h.service.Create(r.Context(), input)
		if err != nil {
			respond.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		respond.JSON(w, http.StatusCreated, category)
	default:
		http.NotFound(w, r)
	}
}

func (h *CategoryHandler) HandleItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.NotFound(w, r)
		return
	}

	id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/categories/"), 10, 64)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid category id")
		return
	}

	var input domain.Category
	if err := respond.Decode(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	category, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, category)
}
