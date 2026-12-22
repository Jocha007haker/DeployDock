package handlers

import (
	"fmt"
	"net/http"

	"deploydock/internal/containers"
	"deploydock/internal/models"
	"deploydock/internal/repository"
	"deploydock/pkg/response"
)

type ContainerHandler struct {
	manager *containers.Manager
	store   repository.Store
}

func NewContainerHandler(manager *containers.Manager, store repository.Store) *ContainerHandler {
	return &ContainerHandler{manager: manager, store: store}
}

func (h *ContainerHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.manager.ListContainers(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "docker_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, list)
}

func (h *ContainerHandler) ListImages(w http.ResponseWriter, r *http.Request) {
	images, err := h.manager.ListImages(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "docker_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, images)
}

func (h *ContainerHandler) Start(w http.ResponseWriter, r *http.Request) {
	h.runAction(w, r, "start")
}

func (h *ContainerHandler) Stop(w http.ResponseWriter, r *http.Request) {
	h.runAction(w, r, "stop")
}

func (h *ContainerHandler) Restart(w http.ResponseWriter, r *http.Request) {
	h.runAction(w, r, "restart")
}

func (h *ContainerHandler) runAction(w http.ResponseWriter, r *http.Request, action string) {
	id := r.PathValue("id")
	if err := h.manager.Action(r.Context(), id, action); err != nil {
		response.Error(w, http.StatusNotFound, "container_error", err.Error())
		return
	}
	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "container",
		Level:   "INFO",
		Message: fmt.Sprintf("Container %s action '%s' executed", id, action),
	})
	response.JSON(w, http.StatusOK, map[string]string{"status": action + "ed", "id": id})
}

func (h *ContainerHandler) Logs(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	logs, err := h.manager.Logs(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "container_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"id": id, "logs": logs})
}
