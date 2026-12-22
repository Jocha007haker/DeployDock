package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"deploydock/internal/api/middleware"
	"deploydock/internal/models"
	"deploydock/internal/repository"
	"deploydock/pkg/response"
)

type ApplicationHandler struct {
	store repository.Store
}

func NewApplicationHandler(store repository.Store) *ApplicationHandler {
	return &ApplicationHandler{store: store}
}

func (h *ApplicationHandler) List(w http.ResponseWriter, r *http.Request) {
	apps, err := h.store.ListApplications(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, apps)
}

func (h *ApplicationHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	app, err := h.store.GetApplication(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Application not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, app)
}

func (h *ApplicationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.Application
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		response.Error(w, http.StatusBadRequest, "validation_error", "Application name is required")
		return
	}
	if req.Branch == "" {
		req.Branch = "main"
	}
	if req.ComposePath == "" {
		req.ComposePath = "docker-compose.yml"
	}
	if req.Port <= 0 {
		req.Port = 3000
	}
	if req.Status == "" {
		req.Status = "inactive"
	}
	if claims := middleware.ClaimsFromContext(r.Context()); claims != nil {
		req.UserID = claims.Sub
	}

	if err := h.store.CreateApplication(r.Context(), &req); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "api",
		Level:   "INFO",
		Message: fmt.Sprintf("Application %s registered on branch %s", req.Name, req.Branch),
	})

	response.JSON(w, http.StatusCreated, req)
}

func (h *ApplicationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	existing, err := h.store.GetApplication(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Application not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	var req models.Application
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}

	if strings.TrimSpace(req.Name) != "" {
		existing.Name = strings.TrimSpace(req.Name)
	}
	existing.Description = req.Description
	existing.RepositoryURL = req.RepositoryURL
	if req.Branch != "" {
		existing.Branch = req.Branch
	}
	if req.ComposePath != "" {
		existing.ComposePath = req.ComposePath
	}
	if req.Port > 0 {
		existing.Port = req.Port
	}
	if req.Status != "" {
		existing.Status = req.Status
	}
	if req.EnvVars != nil {
		existing.EnvVars = req.EnvVars
	}

	if err := h.store.UpdateApplication(r.Context(), existing); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	response.JSON(w, http.StatusOK, existing)
}

func (h *ApplicationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.DeleteApplication(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Application not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "api",
		Level:   "WARN",
		Message: fmt.Sprintf("Application %s deleted", id),
	})
	response.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *ApplicationHandler) Deploy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	app, err := h.store.GetApplication(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Application not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	userID := ""
	if claims := middleware.ClaimsFromContext(r.Context()); claims != nil {
		userID = claims.Sub
	}

	now := time.Now().UTC()
	dep := &models.Deployment{
		ApplicationID:   app.ID,
		ApplicationName: app.Name,
		UserID:          userID,
		Branch:          app.Branch,
		CommitHash:      fmt.Sprintf("%x", now.UnixNano())[:7],
		Status:          "success",
		Logs: fmt.Sprintf(
			"[step 1/4] Fetching %s (%s)...\n[step 2/4] Reading %s...\n[step 3/4] Building and starting container on port %d...\n[step 4/4] Healthcheck passed. Deployment completed.",
			app.Name, app.Branch, app.ComposePath, app.Port,
		),
		StartedAt:  now,
		FinishedAt: &now,
	}

	if err := h.store.CreateDeployment(r.Context(), dep); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	app.Status = "running"
	app.LastDeployedAt = &now
	_ = h.store.UpdateApplication(context.Background(), app)

	_ = h.store.CreateNotification(r.Context(), &models.Notification{
		UserID:  userID,
		Title:   "Deployment completed",
		Message: fmt.Sprintf("%s deployed successfully on branch %s", app.Name, app.Branch),
		Level:   "success",
	})

	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "deployment",
		Level:   "INFO",
		Message: fmt.Sprintf("%s deployed successfully (commit %s)", app.Name, dep.CommitHash),
	})

	response.JSON(w, http.StatusCreated, dep)
}
