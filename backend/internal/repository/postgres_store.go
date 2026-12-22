package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"deploydock/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func mapPGError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrConflict
	}
	return err
}

func (s *PostgresStore) CountUsers(ctx context.Context) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (s *PostgresStore) ListUsers(ctx context.Context) ([]models.User, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, email, password_hash, name, role, created_at, updated_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *PostgresStore) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	var u models.User
	err := s.pool.QueryRow(ctx, `SELECT id, email, password_hash, name, role, created_at, updated_at FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, mapPGError(err)
	}
	return &u, nil
}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := s.pool.QueryRow(ctx, `SELECT id, email, password_hash, name, role, created_at, updated_at FROM users WHERE LOWER(email) = LOWER($1)`, email).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, mapPGError(err)
	}
	return &u, nil
}

func (s *PostgresStore) CreateUser(ctx context.Context, u *models.User) error {
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, name, role) VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`,
		u.Email, u.PasswordHash, u.Name, u.Role,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	return mapPGError(err)
}

func (s *PostgresStore) UpdateUser(ctx context.Context, u *models.User) error {
	var tag pgconn.CommandTag
	var err error
	if u.PasswordHash != "" {
		tag, err = s.pool.Exec(ctx,
			`UPDATE users SET email=$1, password_hash=$2, name=$3, role=$4, updated_at=NOW() WHERE id=$5`,
			u.Email, u.PasswordHash, u.Name, u.Role, u.ID)
	} else {
		tag, err = s.pool.Exec(ctx,
			`UPDATE users SET email=$1, name=$2, role=$3, updated_at=NOW() WHERE id=$4`,
			u.Email, u.Name, u.Role, u.ID)
	}
	if err != nil {
		return mapPGError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteUser(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListApplications(ctx context.Context) ([]models.Application, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, user_id, name, COALESCE(description,''), COALESCE(repository_url,''), branch, compose_path, port, status, env_vars, last_deployed_at, created_at, updated_at FROM applications ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Application, 0)
	for rows.Next() {
		var a models.Application
		var envBytes []byte
		if err := rows.Scan(&a.ID, &a.UserID, &a.Name, &a.Description, &a.RepositoryURL, &a.Branch, &a.ComposePath, &a.Port, &a.Status, &envBytes, &a.LastDeployedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(envBytes, &a.EnvVars)
		if a.EnvVars == nil {
			a.EnvVars = map[string]string{}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *PostgresStore) GetApplication(ctx context.Context, id string) (*models.Application, error) {
	var a models.Application
	var envBytes []byte
	err := s.pool.QueryRow(ctx, `SELECT id, user_id, name, COALESCE(description,''), COALESCE(repository_url,''), branch, compose_path, port, status, env_vars, last_deployed_at, created_at, updated_at FROM applications WHERE id = $1`, id).
		Scan(&a.ID, &a.UserID, &a.Name, &a.Description, &a.RepositoryURL, &a.Branch, &a.ComposePath, &a.Port, &a.Status, &envBytes, &a.LastDeployedAt, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, mapPGError(err)
	}
	_ = json.Unmarshal(envBytes, &a.EnvVars)
	if a.EnvVars == nil {
		a.EnvVars = map[string]string{}
	}
	return &a, nil
}

func (s *PostgresStore) CreateApplication(ctx context.Context, app *models.Application) error {
	if app.EnvVars == nil {
		app.EnvVars = map[string]string{}
	}
	envBytes, _ := json.Marshal(app.EnvVars)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO applications (user_id, name, description, repository_url, branch, compose_path, port, status, env_vars)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id, created_at, updated_at`,
		app.UserID, app.Name, app.Description, app.RepositoryURL, app.Branch, app.ComposePath, app.Port, app.Status, envBytes,
	).Scan(&app.ID, &app.CreatedAt, &app.UpdatedAt)
	return mapPGError(err)
}

func (s *PostgresStore) UpdateApplication(ctx context.Context, app *models.Application) error {
	if app.EnvVars == nil {
		app.EnvVars = map[string]string{}
	}
	envBytes, _ := json.Marshal(app.EnvVars)
	tag, err := s.pool.Exec(ctx,
		`UPDATE applications SET name=$1, description=$2, repository_url=$3, branch=$4, compose_path=$5, port=$6, status=$7, env_vars=$8, last_deployed_at=$9, updated_at=NOW() WHERE id=$10`,
		app.Name, app.Description, app.RepositoryURL, app.Branch, app.ComposePath, app.Port, app.Status, envBytes, app.LastDeployedAt, app.ID,
	)
	if err != nil {
		return mapPGError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	app.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *PostgresStore) DeleteApplication(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM applications WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListDeployments(ctx context.Context, appID string) ([]models.Deployment, error) {
	query := `SELECT d.id, d.application_id, COALESCE(a.name,''), COALESCE(d.user_id::text,''), d.branch, d.commit_hash, d.status, d.logs, d.started_at, d.finished_at, d.created_at
	          FROM deployments d LEFT JOIN applications a ON a.id = d.application_id`
	args := []any{}
	if appID != "" {
		query += ` WHERE d.application_id = $1`
		args = append(args, appID)
	}
	query += ` ORDER BY d.created_at DESC`
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Deployment, 0)
	for rows.Next() {
		var d models.Deployment
		if err := rows.Scan(&d.ID, &d.ApplicationID, &d.ApplicationName, &d.UserID, &d.Branch, &d.CommitHash, &d.Status, &d.Logs, &d.StartedAt, &d.FinishedAt, &d.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *PostgresStore) GetDeployment(ctx context.Context, id string) (*models.Deployment, error) {
	var d models.Deployment
	err := s.pool.QueryRow(ctx,
		`SELECT d.id, d.application_id, COALESCE(a.name,''), COALESCE(d.user_id::text,''), d.branch, d.commit_hash, d.status, d.logs, d.started_at, d.finished_at, d.created_at
		 FROM deployments d LEFT JOIN applications a ON a.id = d.application_id WHERE d.id = $1`, id,
	).Scan(&d.ID, &d.ApplicationID, &d.ApplicationName, &d.UserID, &d.Branch, &d.CommitHash, &d.Status, &d.Logs, &d.StartedAt, &d.FinishedAt, &d.CreatedAt)
	if err != nil {
		return nil, mapPGError(err)
	}
	return &d, nil
}

func (s *PostgresStore) CreateDeployment(ctx context.Context, d *models.Deployment) error {
	var uid *string
	if d.UserID != "" {
		uid = &d.UserID
	}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO deployments (application_id, user_id, branch, commit_hash, status, logs)
		 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, started_at, created_at`,
		d.ApplicationID, uid, d.Branch, d.CommitHash, d.Status, d.Logs,
	).Scan(&d.ID, &d.StartedAt, &d.CreatedAt)
	return mapPGError(err)
}

func (s *PostgresStore) UpdateDeployment(ctx context.Context, d *models.Deployment) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE deployments SET status=$1, logs=$2, finished_at=$3 WHERE id=$4`,
		d.Status, d.Logs, d.FinishedAt, d.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListBackups(ctx context.Context) ([]models.Backup, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT b.id, COALESCE(b.application_id::text,''), COALESCE(a.name,''), b.name, b.backup_type, b.size_bytes, b.checksum, b.status, b.file_path, b.created_at
		 FROM backups b LEFT JOIN applications a ON a.id = b.application_id ORDER BY b.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Backup, 0)
	for rows.Next() {
		var b models.Backup
		if err := rows.Scan(&b.ID, &b.ApplicationID, &b.AppName, &b.Name, &b.BackupType, &b.SizeBytes, &b.Checksum, &b.Status, &b.FilePath, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *PostgresStore) GetBackup(ctx context.Context, id string) (*models.Backup, error) {
	var b models.Backup
	err := s.pool.QueryRow(ctx,
		`SELECT b.id, COALESCE(b.application_id::text,''), COALESCE(a.name,''), b.name, b.backup_type, b.size_bytes, b.checksum, b.status, b.file_path, b.created_at
		 FROM backups b LEFT JOIN applications a ON a.id = b.application_id WHERE b.id = $1`, id,
	).Scan(&b.ID, &b.ApplicationID, &b.AppName, &b.Name, &b.BackupType, &b.SizeBytes, &b.Checksum, &b.Status, &b.FilePath, &b.CreatedAt)
	if err != nil {
		return nil, mapPGError(err)
	}
	return &b, nil
}

func (s *PostgresStore) CreateBackup(ctx context.Context, b *models.Backup) error {
	var appID *string
	if b.ApplicationID != "" {
		appID = &b.ApplicationID
	}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO backups (application_id, name, backup_type, size_bytes, checksum, status, file_path)
		 VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at`,
		appID, b.Name, b.BackupType, b.SizeBytes, b.Checksum, b.Status, b.FilePath,
	).Scan(&b.ID, &b.CreatedAt)
	return mapPGError(err)
}

func (s *PostgresStore) UpdateBackup(ctx context.Context, b *models.Backup) error {
	tag, err := s.pool.Exec(ctx, `UPDATE backups SET status=$1, checksum=$2 WHERE id=$3`, b.Status, b.Checksum, b.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteBackup(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM backups WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListNotifications(ctx context.Context) ([]models.Notification, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, COALESCE(user_id::text,''), title, message, level, is_read, created_at FROM notifications ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Notification, 0)
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Message, &n.Level, &n.Read, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *PostgresStore) CreateNotification(ctx context.Context, n *models.Notification) error {
	var uid *string
	if n.UserID != "" {
		uid = &n.UserID
	}
	return s.pool.QueryRow(ctx,
		`INSERT INTO notifications (user_id, title, message, level, is_read) VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at`,
		uid, n.Title, n.Message, n.Level, n.Read,
	).Scan(&n.ID, &n.CreatedAt)
}

func (s *PostgresStore) MarkNotificationRead(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE notifications SET is_read = TRUE WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) MarkAllNotificationsRead(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET is_read = TRUE WHERE is_read = FALSE`)
	return err
}

func (s *PostgresStore) ListLogs(ctx context.Context, level, source, query string, limit int) ([]models.LogEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	conds := []string{"1=1"}
	args := []any{}
	idx := 1
	if level != "" {
		conds = append(conds, fmt.Sprintf("UPPER(level) = UPPER($%d)", idx))
		args = append(args, level)
		idx++
	}
	if source != "" {
		conds = append(conds, fmt.Sprintf("LOWER(source) = LOWER($%d)", idx))
		args = append(args, source)
		idx++
	}
	if query != "" {
		conds = append(conds, fmt.Sprintf("LOWER(message) LIKE LOWER($%d)", idx))
		args = append(args, "%"+query+"%")
		idx++
	}
	args = append(args, limit)
	sqlQuery := fmt.Sprintf(`SELECT id, source, level, message, metadata, created_at FROM system_logs WHERE %s ORDER BY created_at DESC LIMIT $%d`, strings.Join(conds, " AND "), idx)
	rows, err := s.pool.Query(ctx, sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.LogEntry, 0)
	for rows.Next() {
		var e models.LogEntry
		var metaBytes []byte
		if err := rows.Scan(&e.ID, &e.Source, &e.Level, &e.Message, &metaBytes, &e.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(metaBytes, &e.Metadata)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *PostgresStore) CreateLog(ctx context.Context, entry *models.LogEntry) error {
	if entry.Metadata == nil {
		entry.Metadata = map[string]string{}
	}
	metaBytes, _ := json.Marshal(entry.Metadata)
	return s.pool.QueryRow(ctx,
		`INSERT INTO system_logs (source, level, message, metadata) VALUES ($1,$2,$3,$4) RETURNING id, created_at`,
		entry.Source, entry.Level, entry.Message, metaBytes,
	).Scan(&entry.ID, &entry.CreatedAt)
}

func (s *PostgresStore) GetSettings(ctx context.Context) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func (s *PostgresStore) UpdateSettings(ctx context.Context, values map[string]string) error {
	for k, v := range values {
		if _, err := s.pool.Exec(ctx,
			`INSERT INTO settings (key, value, updated_at) VALUES ($1, $2, NOW()) ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()`,
			k, v,
		); err != nil {
			return err
		}
	}
	return nil
}
