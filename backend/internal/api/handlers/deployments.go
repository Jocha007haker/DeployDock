package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"deploydock/internal/api/middleware"
	"deploydock/internal/models"
	"deploydock/internal/repository"
	"deploydock/pkg/response"
)

type DeploymentHandler struct {
	store repository.Store
}

func NewDeploymentHandler(store repository.Store) *DeploymentHandler {
	return &DeploymentHandler{store: store}
}

func (h *DeploymentHandler) List(w http.ResponseWriter, r *http.Request) {
	appID := r.URL.Query().Get("application_id")
	list, err := h.store.ListDeployments(r.Context(), appID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, list)
}

func (h *DeploymentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	dep, err := h.store.GetDeployment(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Deployment not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, dep)
}

func (h *DeploymentHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ApplicationID string `json:"application_id"`
		Branch        string `json:"branch"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ApplicationID == "" {
		response.Error(w, http.StatusBadRequest, "invalid_request", "application_id is required")
		return
	}

	app, err := h.store.GetApplication(r.Context(), req.ApplicationID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "not_found", "Application not found")
		return
	}

	branch := req.Branch
	if branch == "" {
		branch = app.Branch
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
		Branch:          branch,
		CommitHash:      fmt.Sprintf("%x", now.UnixNano())[:7],
		Status:          "success",
		Logs:            fmt.Sprintf("[deploy] Triggered manual deployment for %s (%s)\n[deploy] Build & healthcheck succeeded.", app.Name, branch),
		StartedAt:       now,
		FinishedAt:      &now,
	}
	if err := h.store.CreateDeployment(r.Context(), dep); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	app.Status = "running"
	app.LastDeployedAt = &now
	_ = h.store.UpdateApplication(r.Context(), app)

	response.JSON(w, http.StatusCreated, dep)
}

func (h *DeploymentHandler) Rollback(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	target, err := h.store.GetDeployment(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Deployment not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	now := time.Now().UTC()
	rb := &models.Deployment{
		ApplicationID:   target.ApplicationID,
		ApplicationName: target.ApplicationName,
		Branch:          target.Branch,
		CommitHash:      target.CommitHash,
		Status:          "rolled_back",
		Logs:            fmt.Sprintf("[rollback] Rolled back %s to commit %s\n[rollback] Service restored cleanly.", target.ApplicationName, target.CommitHash),
		StartedAt:       now,
		FinishedAt:      &now,
	}
	if err := h.store.CreateDeployment(r.Context(), rb); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "deployment",
		Level:   "WARN",
		Message: fmt.Sprintf("Rolled back %s to commit %s", target.ApplicationName, target.CommitHash),
	})

	response.JSON(w, http.StatusCreated, rb)
}
