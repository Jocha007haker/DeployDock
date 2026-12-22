package repository

import (
	"context"
	"errors"

	"deploydock/internal/models"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrConflict = errors.New("resource already exists")
)

type Store interface {
	// Users
	CountUsers(ctx context.Context) (int, error)
	ListUsers(ctx context.Context) ([]models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateUser(ctx context.Context, u *models.User) error
	UpdateUser(ctx context.Context, u *models.User) error
	DeleteUser(ctx context.Context, id string) error

	// Applications
	ListApplications(ctx context.Context) ([]models.Application, error)
	GetApplication(ctx context.Context, id string) (*models.Application, error)
	CreateApplication(ctx context.Context, app *models.Application) error
	UpdateApplication(ctx context.Context, app *models.Application) error
	DeleteApplication(ctx context.Context, id string) error

	// Deployments
	ListDeployments(ctx context.Context, appID string) ([]models.Deployment, error)
	GetDeployment(ctx context.Context, id string) (*models.Deployment, error)
	CreateDeployment(ctx context.Context, d *models.Deployment) error
	UpdateDeployment(ctx context.Context, d *models.Deployment) error

	// Backups
	ListBackups(ctx context.Context) ([]models.Backup, error)
	GetBackup(ctx context.Context, id string) (*models.Backup, error)
	CreateBackup(ctx context.Context, b *models.Backup) error
	UpdateBackup(ctx context.Context, b *models.Backup) error
	DeleteBackup(ctx context.Context, id string) error

	// Notifications
	ListNotifications(ctx context.Context) ([]models.Notification, error)
	CreateNotification(ctx context.Context, n *models.Notification) error
	MarkNotificationRead(ctx context.Context, id string) error
	MarkAllNotificationsRead(ctx context.Context) error

	// Logs
	ListLogs(ctx context.Context, level, source, query string, limit int) ([]models.LogEntry, error)
	CreateLog(ctx context.Context, entry *models.LogEntry) error

	// Settings
	GetSettings(ctx context.Context) (map[string]string, error)
	UpdateSettings(ctx context.Context, values map[string]string) error
}
