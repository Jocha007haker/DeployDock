package routes

import (
	"net/http"

	"deploydock/internal/api/handlers"
	"deploydock/internal/api/middleware"
	"deploydock/internal/containers"
	"deploydock/internal/repository"
)

func New(store repository.Store, cm *containers.Manager, jwtSecret string) http.Handler {
	mux := http.NewServeMux()

	authH := handlers.NewAuthHandler(store, jwtSecret)
	dashH := handlers.NewDashboardHandler(store, cm)
	appH := handlers.NewApplicationHandler(store)
	ctrH := handlers.NewContainerHandler(cm, store)
	depH := handlers.NewDeploymentHandler(store)
	bkpH := handlers.NewBackupHandler(store)
	sysH := handlers.NewSystemHandler(store)

	// Public endpoints
	mux.HandleFunc("GET /api/health", handlers.Health)
	mux.HandleFunc("POST /api/auth/login", authH.Login)
	mux.HandleFunc("POST /api/auth/register", authH.Register)

	// Protected endpoints
	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/auth/me", authH.Me)

	protected.HandleFunc("GET /api/dashboard", dashH.GetDashboard)
	protected.HandleFunc("GET /api/monitoring", dashH.GetMonitoring)
	protected.HandleFunc("GET /api/network", dashH.GetNetwork)

	protected.HandleFunc("GET /api/applications", appH.List)
	protected.HandleFunc("POST /api/applications", appH.Create)
	protected.HandleFunc("GET /api/applications/{id}", appH.Get)
	protected.HandleFunc("PUT /api/applications/{id}", appH.Update)
	protected.HandleFunc("DELETE /api/applications/{id}", appH.Delete)
	protected.HandleFunc("POST /api/applications/{id}/deploy", appH.Deploy)

	protected.HandleFunc("GET /api/containers", ctrH.List)
	protected.HandleFunc("POST /api/containers/{id}/start", ctrH.Start)
	protected.HandleFunc("POST /api/containers/{id}/stop", ctrH.Stop)
	protected.HandleFunc("POST /api/containers/{id}/restart", ctrH.Restart)
	protected.HandleFunc("GET /api/containers/{id}/logs", ctrH.Logs)
	protected.HandleFunc("GET /api/images", ctrH.ListImages)

	protected.HandleFunc("GET /api/deployments", depH.List)
	protected.HandleFunc("POST /api/deployments", depH.Create)
	protected.HandleFunc("GET /api/deployments/{id}", depH.Get)
	protected.HandleFunc("POST /api/deployments/{id}/rollback", depH.Rollback)

	protected.HandleFunc("GET /api/backups", bkpH.List)
	protected.HandleFunc("POST /api/backups", bkpH.Create)
	protected.HandleFunc("POST /api/backups/{id}/verify", bkpH.Verify)
	protected.HandleFunc("POST /api/backups/{id}/restore", bkpH.Restore)
	protected.HandleFunc("DELETE /api/backups/{id}", bkpH.Delete)

	protected.HandleFunc("GET /api/logs", sysH.ListLogs)
	protected.HandleFunc("GET /api/notifications", sysH.ListNotifications)
	protected.HandleFunc("POST /api/notifications/{id}/read", sysH.MarkNotificationRead)
	protected.HandleFunc("POST /api/notifications/read-all", sysH.MarkAllNotificationsRead)

	protected.HandleFunc("GET /api/users", sysH.ListUsers)
	protected.HandleFunc("POST /api/users", sysH.CreateUser)
	protected.HandleFunc("DELETE /api/users/{id}", sysH.DeleteUser)

	protected.HandleFunc("GET /api/settings", sysH.GetSettings)
	protected.HandleFunc("PUT /api/settings", sysH.UpdateSettings)

	mux.Handle("/api/", middleware.RequireAuth(jwtSecret, protected))

	return mux
}
