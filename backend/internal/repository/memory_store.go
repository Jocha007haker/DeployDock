package repository

import (
	"context"
	"crypto/rand"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"deploydock/internal/auth"
	"deploydock/internal/models"
)

type MemoryStore struct {
	mu            sync.RWMutex
	users         map[string]models.User
	applications  map[string]models.Application
	deployments   map[string]models.Deployment
	backups       map[string]models.Backup
	notifications map[string]models.Notification
	logs          []models.LogEntry
	settings      map[string]string
}

func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{
		users:         make(map[string]models.User),
		applications:  make(map[string]models.Application),
		deployments:   make(map[string]models.Deployment),
		backups:       make(map[string]models.Backup),
		notifications: make(map[string]models.Notification),
		logs:          make([]models.LogEntry, 0, 64),
		settings:      make(map[string]string),
	}
	s.seed()
	return s
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (s *MemoryStore) seed() {
	now := time.Now().UTC()
	adminHash, _ := auth.HashPassword("admin123")
	opHash, _ := auth.HashPassword("operator123")

	adminID := "11111111-1111-4111-8111-111111111111"
	opID := "22222222-2222-4222-8222-222222222222"

	s.users[adminID] = models.User{
		ID:           adminID,
		Email:        "admin@deploydock.local",
		PasswordHash: adminHash,
		Name:         "Administrator",
		Role:         "admin",
		CreatedAt:    now.Add(-72 * time.Hour),
		UpdatedAt:    now.Add(-72 * time.Hour),
	}
	s.users[opID] = models.User{
		ID:           opID,
		Email:        "operator@deploydock.local",
		PasswordHash: opHash,
		Name:         "DevOps Operator",
		Role:         "operator",
		CreatedAt:    now.Add(-48 * time.Hour),
		UpdatedAt:    now.Add(-48 * time.Hour),
	}

	app1 := "aaaa1111-1111-4111-8111-111111111111"
	app2 := "aaaa2222-2222-4222-8222-222222222222"
	app3 := "aaaa3333-3333-4333-8333-333333333333"
	app4 := "aaaa4444-4444-4444-8444-444444444444"

	t1 := now.Add(-12 * time.Minute)
	t2 := now.Add(-34 * time.Minute)
	t3 := now.Add(-1 * time.Hour)
	t4 := now.Add(-3 * time.Hour)

	s.applications[app1] = models.Application{
		ID: app1, UserID: adminID, Name: "api-production",
		Description: "Core REST API gateway service", RepositoryURL: "https://github.com/Jocha007haker/api-production",
		Branch: "main", ComposePath: "docker-compose.yml", Port: 8081, Status: "running",
		EnvVars: map[string]string{"APP_ENV": "production", "LOG_LEVEL": "info"}, LastDeployedAt: &t1,
		CreatedAt: now.Add(-48 * time.Hour), UpdatedAt: t1,
	}
	s.applications[app2] = models.Application{
		ID: app2, UserID: adminID, Name: "frontend-dashboard",
		Description: "Customer-facing web application", RepositoryURL: "https://github.com/Jocha007haker/frontend-dashboard",
		Branch: "main", ComposePath: "docker-compose.yml", Port: 4201, Status: "running",
		EnvVars: map[string]string{"NODE_ENV": "production"}, LastDeployedAt: &t2,
		CreatedAt: now.Add(-36 * time.Hour), UpdatedAt: t2,
	}
	s.applications[app3] = models.Application{
		ID: app3, UserID: opID, Name: "worker-service",
		Description: "Async background job processor", RepositoryURL: "https://github.com/Jocha007haker/worker-service",
		Branch: "develop", ComposePath: "compose.worker.yml", Port: 9090, Status: "failed",
		EnvVars: map[string]string{"CONCURRENCY": "4"}, LastDeployedAt: &t3,
		CreatedAt: now.Add(-24 * time.Hour), UpdatedAt: t3,
	}
	s.applications[app4] = models.Application{
		ID: app4, UserID: adminID, Name: "database-service",
		Description: "Primary PostgreSQL cluster", RepositoryURL: "https://github.com/Jocha007haker/database-service",
		Branch: "main", ComposePath: "docker-compose.db.yml", Port: 5432, Status: "running",
		EnvVars: map[string]string{"POSTGRES_DB": "deploydock"}, LastDeployedAt: &t4,
		CreatedAt: now.Add(-72 * time.Hour), UpdatedAt: t4,
	}

	d1, d2, d3, d4 := newUUID(), newUUID(), newUUID(), newUUID()
	s.deployments[d1] = models.Deployment{
		ID: d1, ApplicationID: app1, ApplicationName: "api-production", UserID: adminID,
		Branch: "main", CommitHash: "791fb09", Status: "success",
		Logs: "[step 1/4] Cloning repository...\n[step 2/4] Building Docker image...\n[step 3/4] Running healthchecks...\n[step 4/4] Deployment completed successfully.",
		StartedAt: t1.Add(-2 * time.Minute), FinishedAt: &t1, CreatedAt: t1.Add(-2 * time.Minute),
	}
	s.deployments[d2] = models.Deployment{
		ID: d2, ApplicationID: app2, ApplicationName: "frontend-dashboard", UserID: adminID,
		Branch: "main", CommitHash: "9ba7026", Status: "success",
		Logs: "[step 1/3] Installing dependencies...\n[step 2/3] Building Angular bundle...\n[step 3/3] Container healthy on port 4201.",
		StartedAt: t2.Add(-3 * time.Minute), FinishedAt: &t2, CreatedAt: t2.Add(-3 * time.Minute),
	}
	s.deployments[d3] = models.Deployment{
		ID: d3, ApplicationID: app3, ApplicationName: "worker-service", UserID: opID,
		Branch: "develop", CommitHash: "5f8e1f5", Status: "failed",
		Logs: "[step 1/3] Pulling develop branch...\n[step 2/3] Building worker image...\n[error] Healthcheck timeout after 30s on port 9090.",
		StartedAt: t3.Add(-1 * time.Minute), FinishedAt: &t3, CreatedAt: t3.Add(-1 * time.Minute),
	}
	s.deployments[d4] = models.Deployment{
		ID: d4, ApplicationID: app4, ApplicationName: "database-service", UserID: adminID,
		Branch: "main", CommitHash: "d16b02e", Status: "success",
		Logs: "[step 1/2] Starting postgres:16-alpine...\n[step 2/2] Database ready to accept connections.",
		StartedAt: t4.Add(-1 * time.Minute), FinishedAt: &t4, CreatedAt: t4.Add(-1 * time.Minute),
	}

	b1, b2 := newUUID(), newUUID()
	s.backups[b1] = models.Backup{
		ID: b1, ApplicationID: app4, AppName: "database-service",
		Name: "postgres-daily-20261222.tar.gz", BackupType: "scheduled",
		SizeBytes: 148291040, Checksum: "sha256:e3b0c44298fc1c149afbf4c8996fb924",
		Status: "verified", FilePath: "/var/backups/deploydock/postgres-daily-20261222.tar.gz",
		CreatedAt: now.Add(-6 * time.Hour),
	}
	s.backups[b2] = models.Backup{
		ID: b2, ApplicationID: app1, AppName: "api-production",
		Name: "api-config-snapshot.tar.gz", BackupType: "manual",
		SizeBytes: 12582912, Checksum: "sha256:9f86d081884c7d659a2feaa0c55ad015",
		Status: "completed", FilePath: "/var/backups/deploydock/api-config-snapshot.tar.gz",
		CreatedAt: now.Add(-2 * time.Hour),
	}

	n1, n2, n3 := newUUID(), newUUID(), newUUID()
	s.notifications[n1] = models.Notification{
		ID: n1, UserID: adminID, Title: "Deployment completed",
		Message: "api-production deployed successfully on branch main", Level: "success", Read: false, CreatedAt: t1,
	}
	s.notifications[n2] = models.Notification{
		ID: n2, UserID: adminID, Title: "Deployment failed",
		Message: "worker-service failed healthcheck on branch develop", Level: "error", Read: false, CreatedAt: t3,
	}
	s.notifications[n3] = models.Notification{
		ID: n3, UserID: adminID, Title: "Scheduled backup verified",
		Message: "postgres-daily-20261222.tar.gz passed SHA-256 integrity check", Level: "info", Read: true, CreatedAt: now.Add(-6 * time.Hour),
	}

	s.logs = []models.LogEntry{
		{ID: newUUID(), Source: "deployment", Level: "INFO", Message: "api-production deployed successfully (commit 791fb09)", CreatedAt: t1},
		{ID: newUUID(), Source: "container", Level: "INFO", Message: "Container deploydock-frontend restarted cleanly", CreatedAt: now.Add(-28 * time.Minute)},
		{ID: newUUID(), Source: "api", Level: "WARN", Message: "Environment variables updated for api-production", CreatedAt: now.Add(-45 * time.Minute)},
		{ID: newUUID(), Source: "deployment", Level: "ERROR", Message: "worker-service deployment failed: healthcheck timeout", CreatedAt: t3},
		{ID: newUUID(), Source: "system", Level: "INFO", Message: "DeployDock control plane initialized", CreatedAt: now.Add(-4 * time.Hour)},
	}

	s.settings = map[string]string{
		"instance_name":        "DeployDock Production",
		"domain":               "deploydock.local",
		"auto_backup_enabled":  "true",
		"backup_retention_days": "14",
		"webhook_notifications": "false",
		"docker_socket_path":   "/var/run/docker.sock",
		"default_branch":       "main",
	}
}

func (s *MemoryStore) CountUsers(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.users), nil
}

func (s *MemoryStore) ListUsers(_ context.Context) ([]models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) GetUserByID(_ context.Context, id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &u, nil
}

func (s *MemoryStore) GetUserByEmail(_ context.Context, email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	target := strings.ToLower(strings.TrimSpace(email))
	for _, u := range s.users {
		if strings.ToLower(u.Email) == target {
			copyU := u
			return &copyU, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) CreateUser(_ context.Context, u *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.users {
		if strings.EqualFold(existing.Email, u.Email) {
			return ErrConflict
		}
	}
	if u.ID == "" {
		u.ID = newUUID()
	}
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now
	s.users[u.ID] = *u
	return nil
}

func (s *MemoryStore) UpdateUser(_ context.Context, u *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.users[u.ID]
	if !ok {
		return ErrNotFound
	}
	u.CreatedAt = existing.CreatedAt
	if u.PasswordHash == "" {
		u.PasswordHash = existing.PasswordHash
	}
	u.UpdatedAt = time.Now().UTC()
	s.users[u.ID] = *u
	return nil
}

func (s *MemoryStore) DeleteUser(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return ErrNotFound
	}
	delete(s.users, id)
	return nil
}

func (s *MemoryStore) ListApplications(_ context.Context) ([]models.Application, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Application, 0, len(s.applications))
	for _, a := range s.applications {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) GetApplication(_ context.Context, id string) (*models.Application, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.applications[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &a, nil
}

func (s *MemoryStore) CreateApplication(_ context.Context, app *models.Application) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if app.ID == "" {
		app.ID = newUUID()
	}
	now := time.Now().UTC()
	app.CreatedAt = now
	app.UpdatedAt = now
	if app.EnvVars == nil {
		app.EnvVars = map[string]string{}
	}
	s.applications[app.ID] = *app
	return nil
}

func (s *MemoryStore) UpdateApplication(_ context.Context, app *models.Application) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.applications[app.ID]
	if !ok {
		return ErrNotFound
	}
	app.CreatedAt = existing.CreatedAt
	app.UpdatedAt = time.Now().UTC()
	if app.EnvVars == nil {
		app.EnvVars = map[string]string{}
	}
	s.applications[app.ID] = *app
	return nil
}

func (s *MemoryStore) DeleteApplication(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.applications[id]; !ok {
		return ErrNotFound
	}
	delete(s.applications, id)
	return nil
}

func (s *MemoryStore) ListDeployments(_ context.Context, appID string) ([]models.Deployment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Deployment, 0, len(s.deployments))
	for _, d := range s.deployments {
		if appID != "" && d.ApplicationID != appID {
			continue
		}
		if d.ApplicationName == "" {
			if app, ok := s.applications[d.ApplicationID]; ok {
				d.ApplicationName = app.Name
			}
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) GetDeployment(_ context.Context, id string) (*models.Deployment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.deployments[id]
	if !ok {
		return nil, ErrNotFound
	}
	if d.ApplicationName == "" {
		if app, ok := s.applications[d.ApplicationID]; ok {
			d.ApplicationName = app.Name
		}
	}
	return &d, nil
}

func (s *MemoryStore) CreateDeployment(_ context.Context, d *models.Deployment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d.ID == "" {
		d.ID = newUUID()
	}
	now := time.Now().UTC()
	if d.StartedAt.IsZero() {
		d.StartedAt = now
	}
	d.CreatedAt = now
	if app, ok := s.applications[d.ApplicationID]; ok {
		d.ApplicationName = app.Name
	}
	s.deployments[d.ID] = *d
	return nil
}

func (s *MemoryStore) UpdateDeployment(_ context.Context, d *models.Deployment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.deployments[d.ID]; !ok {
		return ErrNotFound
	}
	s.deployments[d.ID] = *d
	return nil
}

func (s *MemoryStore) ListBackups(_ context.Context) ([]models.Backup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Backup, 0, len(s.backups))
	for _, b := range s.backups {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) GetBackup(_ context.Context, id string) (*models.Backup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.backups[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &b, nil
}

func (s *MemoryStore) CreateBackup(_ context.Context, b *models.Backup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b.ID == "" {
		b.ID = newUUID()
	}
	b.CreatedAt = time.Now().UTC()
	if b.ApplicationID != "" {
		if app, ok := s.applications[b.ApplicationID]; ok {
			b.AppName = app.Name
		}
	}
	s.backups[b.ID] = *b
	return nil
}

func (s *MemoryStore) UpdateBackup(_ context.Context, b *models.Backup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.backups[b.ID]; !ok {
		return ErrNotFound
	}
	s.backups[b.ID] = *b
	return nil
}

func (s *MemoryStore) DeleteBackup(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.backups[id]; !ok {
		return ErrNotFound
	}
	delete(s.backups, id)
	return nil
}

func (s *MemoryStore) ListNotifications(_ context.Context) ([]models.Notification, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]models.Notification, 0, len(s.notifications))
	for _, n := range s.notifications {
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) CreateNotification(_ context.Context, n *models.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n.ID == "" {
		n.ID = newUUID()
	}
	n.CreatedAt = time.Now().UTC()
	s.notifications[n.ID] = *n
	return nil
}

func (s *MemoryStore) MarkNotificationRead(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.notifications[id]
	if !ok {
		return ErrNotFound
	}
	n.Read = true
	s.notifications[id] = n
	return nil
}

func (s *MemoryStore) MarkAllNotificationsRead(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, n := range s.notifications {
		n.Read = true
		s.notifications[id] = n
	}
	return nil
}

func (s *MemoryStore) ListLogs(_ context.Context, level, source, query string, limit int) ([]models.LogEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 {
		limit = 100
	}
	lvl := strings.ToUpper(strings.TrimSpace(level))
	src := strings.ToLower(strings.TrimSpace(source))
	q := strings.ToLower(strings.TrimSpace(query))

	out := make([]models.LogEntry, 0, len(s.logs))
	for i := len(s.logs) - 1; i >= 0; i-- {
		entry := s.logs[i]
		if lvl != "" && strings.ToUpper(entry.Level) != lvl {
			continue
		}
		if src != "" && strings.ToLower(entry.Source) != src {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(entry.Message), q) {
			continue
		}
		out = append(out, entry)
		if len(out) >= limit {
			break
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *MemoryStore) CreateLog(_ context.Context, entry *models.LogEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.ID == "" {
		entry.ID = newUUID()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	s.logs = append(s.logs, *entry)
	return nil
}

func (s *MemoryStore) GetSettings(_ context.Context) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.settings))
	for k, v := range s.settings {
		out[k] = v
	}
	return out, nil
}

func (s *MemoryStore) UpdateSettings(_ context.Context, values map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range values {
		s.settings[k] = v
	}
	return nil
}
