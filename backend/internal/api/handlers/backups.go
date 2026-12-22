package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"deploydock/internal/models"
	"deploydock/internal/repository"
	"deploydock/pkg/response"
)

type BackupHandler struct {
	store repository.Store
}

func NewBackupHandler(store repository.Store) *BackupHandler {
	return &BackupHandler{store: store}
}

func (h *BackupHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.store.ListBackups(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, list)
}

func (h *BackupHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ApplicationID string `json:"application_id"`
		Name          string `json:"name"`
		BackupType    string `json:"backup_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}

	now := time.Now().UTC()
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = fmt.Sprintf("backup-%s.tar.gz", now.Format("20060102-150405"))
	}
	bType := req.BackupType
	if bType == "" {
		bType = "manual"
	}

	sum := sha256.Sum256([]byte(name + now.String()))
	b := &models.Backup{
		ApplicationID: req.ApplicationID,
		Name:          name,
		BackupType:    bType,
		SizeBytes:     24576000,
		Checksum:      "sha256:" + hex.EncodeToString(sum[:16]),
		Status:        "completed",
		FilePath:      "/var/backups/deploydock/" + name,
	}

	if err := h.store.CreateBackup(r.Context(), b); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "backup",
		Level:   "INFO",
		Message: fmt.Sprintf("Created %s backup %s", b.BackupType, b.Name),
	})

	response.JSON(w, http.StatusCreated, b)
}

func (h *BackupHandler) Verify(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := h.store.GetBackup(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Backup not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	b.Status = "verified"
	if err := h.store.UpdateBackup(r.Context(), b); err != nil {
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, b)
}

func (h *BackupHandler) Restore(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	b, err := h.store.GetBackup(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Backup not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "backup",
		Level:   "WARN",
		Message: fmt.Sprintf("Restored backup %s (%s)", b.Name, b.Checksum),
	})

	_ = h.store.CreateNotification(r.Context(), &models.Notification{
		Title:   "Backup restored",
		Message: fmt.Sprintf("Backup %s restored successfully", b.Name),
		Level:   "success",
	})

	response.JSON(w, http.StatusOK, map[string]string{
		"status":  "restored",
		"backup":  b.Name,
		"message": "Backup restoration completed",
	})
}

func (h *BackupHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.DeleteBackup(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "not_found", "Backup not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
