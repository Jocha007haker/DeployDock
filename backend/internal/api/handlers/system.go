package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"deploydock/internal/auth"
	"deploydock/internal/models"
	"deploydock/internal/repository"
	"deploydock/pkg/response"
)

type SystemHandler struct {
	store repository.Store
}

func NewSystemHandler(store repository.Store) *SystemHandler {
	return &SystemHandler{store: store}
}

func (h *SystemHandler) ListLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	logs, err := h.store.ListLogs(r.Context(), q.Get("level"), q.Get("source"), q.Get("q"), limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, logs)
}

func (h *SystemHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.ListNotifications(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, list)
}

func (h *SystemHandler) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.MarkNotificationRead(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Notification not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "read"})
}

func (h *SystemHandler) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	if err := h.store.MarkAllNotificationsRead(r.Context()); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "all_read"})
}

func (h *SystemHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ListUsers(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, users)
}

func (h *SystemHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	if req.Email == "" || req.Name == "" || len(req.Password) < 6 {
		response.Error(w, http.StatusBadRequest, "validation_error", "Email, name, and password (min 6 chars) are required")
		return
	}
	if req.Role == "" {
		req.Role = "user"
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}
	u := &models.User{
		Email:        req.Email,
		Name:         req.Name,
		Role:         req.Role,
		PasswordHash: hash,
	}
	if err := h.store.CreateUser(r.Context(), u); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			response.Error(w, http.StatusConflict, "conflict", "Email already exists")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, u)
}

func (h *SystemHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.DeleteUser(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "User not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *SystemHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.store.GetSettings(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, settings)
}

func (h *SystemHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var values map[string]string
	if err := json.NewDecoder(r.Body).Decode(&values); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}
	if err := h.store.UpdateSettings(r.Context(), values); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "system",
		Level:   "INFO",
		Message: "System settings updated",
	})
	updated, _ := h.store.GetSettings(r.Context())
	response.JSON(w, http.StatusOK, updated)
}
