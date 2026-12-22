package handlers

import (
	"net/http"

	"deploydock/internal/containers"
	"deploydock/internal/models"
	"deploydock/internal/monitoring"
	"deploydock/internal/repository"
	"deploydock/pkg/response"
)

type DashboardHandler struct {
	store      repository.Store
	containers *containers.Manager
}

func NewDashboardHandler(store repository.Store, cm *containers.Manager) *DashboardHandler {
	return &DashboardHandler{store: store, containers: cm}
}

func (h *DashboardHandler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ctrs, _ := h.containers.ListContainers(ctx)
	active := 0
	for _, c := range ctrs {
		if c.State == "running" {
			active++
		}
	}

	apps, _ := h.store.ListApplications(ctx)
	deployments, _ := h.store.ListDeployments(ctx, "")
	if len(deployments) > 5 {
		deployments = deployments[:5]
	}

	logs, _ := h.store.ListLogs(ctx, "", "", "", 6)
	notifs, _ := h.store.ListNotifications(ctx)
	unread := 0
	for _, n := range notifs {
		if !n.Read {
			unread++
		}
	}

	metrics := monitoring.Collect(h.containers.IsDockerAvailable(), active, len(ctrs), len(apps))

	response.JSON(w, http.StatusOK, models.DashboardData{
		Metrics:           metrics,
		RecentDeployments: deployments,
		RecentLogs:        logs,
		UnreadAlerts:      unread,
	})
}

func (h *DashboardHandler) GetMonitoring(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ctrs, _ := h.containers.ListContainers(ctx)
	active := 0
	for _, c := range ctrs {
		if c.State == "running" {
			active++
		}
	}
	apps, _ := h.store.ListApplications(ctx)
	metrics := monitoring.Collect(h.containers.IsDockerAvailable(), active, len(ctrs), len(apps))
	response.JSON(w, http.StatusOK, metrics)
}

func (h *DashboardHandler) GetNetwork(w http.ResponseWriter, r *http.Request) {
	networks, err := h.containers.ListNetworks(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "network_error", err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"networks": networks,
		"proxy": map[string]any{
			"engine": "nginx",
			"status": "active",
			"tls":    "configured",
		},
	})
}
