# DeployDock REST API Reference

Base URL: `http://localhost:8080/api` (or `/api` behind Nginx).

All endpoints except `/api/health`, `/api/auth/login`, and `/api/auth/register` require `Authorization: Bearer <jwt_token>`.

## Authentication
- `POST /api/auth/login` — Authenticate with `{ email, password }` and receive `{ token, user }`.
- `POST /api/auth/register` — Create a new user `{ name, email, password }`.
- `GET /api/auth/me` — Return the authenticated user profile.

## Dashboard & Telemetry
- `GET /api/health` — Public health check (`{ status, service, version }`).
- `GET /api/dashboard` — Aggregated metrics, recent deployments, recent logs, unread alerts.
- `GET /api/monitoring` — Host/runtime CPU, memory, disk, network stats, and 12-point history.
- `GET /api/network` — Docker virtual networks and Nginx reverse proxy status.

## Applications
- `GET /api/applications` — List registered applications.
- `POST /api/applications` — Register a new application.
- `GET /api/applications/{id}` — Fetch application details.
- `PUT /api/applications/{id}` — Update application configuration.
- `DELETE /api/applications/{id}` — Delete an application.
- `POST /api/applications/{id}/deploy` — Trigger a deployment for the application.

## Containers & Images
- `GET /api/containers` — List containers.
- `POST /api/containers/{id}/start` — Start a container.
- `POST /api/containers/{id}/stop` — Stop a container.
- `POST /api/containers/{id}/restart` — Restart a container.
- `GET /api/containers/{id}/logs` — Retrieve container logs.
- `GET /api/images` — List Docker images.

## Deployments
- `GET /api/deployments` — List deployment history (optional `?application_id=`).
- `POST /api/deployments` — Trigger deployment `{ application_id, branch }`.
- `GET /api/deployments/{id}` — Get deployment details and logs.
- `POST /api/deployments/{id}/rollback` — Roll back to a previous deployment.

## Backups
- `GET /api/backups` — List backups.
- `POST /api/backups` — Create backup `{ name, backup_type, application_id }`.
- `POST /api/backups/{id}/verify` — Mark/verify backup checksum integrity.
- `POST /api/backups/{id}/restore` — Restore from backup.
- `DELETE /api/backups/{id}` — Delete backup record.

## System, Logs, Notifications, Users & Settings
- `GET /api/logs` — Query logs (`?level=`, `?source=`, `?q=`, `?limit=`).
- `GET /api/notifications` — List notifications.
- `POST /api/notifications/{id}/read` — Mark notification as read.
- `POST /api/notifications/read-all` — Mark all notifications as read.
- `GET /api/users` / `POST /api/users` / `DELETE /api/users/{id}` — User management.
- `GET /api/settings` / `PUT /api/settings` — Platform settings.
