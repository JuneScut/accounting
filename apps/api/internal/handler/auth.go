package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"accounting/apps/api/internal/repository/sqlite"
	"accounting/apps/api/internal/respond"
	"accounting/apps/api/internal/service"
)

type AuthHandler struct {
	service *service.AuthService
}

type authCredentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewAuthHandler(db *sql.DB) *AuthHandler {
	return &AuthHandler{service: service.NewAuthService(sqlite.NewAuthRepository(db))}
}

func (h *AuthHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	var input authCredentialsRequest
	if err := respond.Decode(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	session, err := h.service.Register(r.Context(), input.Email, input.Password)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "email already registered" {
			status = http.StatusConflict
		}
		respond.Error(w, status, err.Error())
		return
	}

	respond.JSON(w, http.StatusCreated, session)
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	var input authCredentialsRequest
	if err := respond.Decode(r, &input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	session, err := h.service.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		status := http.StatusUnauthorized
		if err.Error() != "invalid email or password" {
			status = http.StatusBadRequest
		}
		respond.Error(w, status, err.Error())
		return
	}

	respond.JSON(w, http.StatusOK, session)
}

func (h *AuthHandler) HandleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	user, err := h.service.CurrentUser(r.Context(), bearerToken(r))
	if err != nil {
		status := http.StatusUnauthorized
		if !errors.Is(err, sql.ErrNoRows) && err.Error() != "missing auth token" {
			status = http.StatusBadRequest
		}
		respond.Error(w, status, "unauthorized")
		return
	}

	respond.JSON(w, http.StatusOK, user)
}

func (h *AuthHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	if err := h.service.Logout(r.Context(), bearerToken(r)); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func bearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return ""
	}
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok {
		return ""
	}
	return strings.TrimSpace(token)
}

func requireCurrentUser(r *http.Request, authService *service.AuthService) (int64, error) {
	user, err := authService.CurrentUser(r.Context(), bearerToken(r))
	if err != nil {
		return 0, err
	}
	return user.ID, nil
}
