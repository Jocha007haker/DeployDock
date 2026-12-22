# DeployDock Architecture

DeployDock is a client-server infrastructure management platform built with Angular 22 and Go.

## Layers

1. **Frontend (`frontend/`)**:
   - Standalone Angular 22 components with signal-based reactive state.
   - `AuthService` and `authInterceptor` manage JWT Bearer authentication.
   - Protected routes via `authGuard` inside a persistent `Layout` (Sidebar + Topbar).

2. **Backend (`backend/`)**:
   - `cmd/server/main.go`: Boots configuration, selects `PostgresStore` (when `DATABASE_URL` is configured) or `MemoryStore` (zero-config local/demo mode), initializes `containers.Manager`, and serves HTTP routes with CORS and JWT middleware.
   - `internal/api/handlers`: Domain-separated REST handlers.
   - `internal/repository`: `Store` interface implemented by `PostgresStore` and `MemoryStore`.
   - `internal/containers`: Wraps Docker CLI when available, falling back to a stateful simulated runtime for environments without Docker.
   - `internal/monitoring`: Collects runtime and host telemetry.

3. **Infrastructure (`infrastructure/`)**:
   - Multi-stage Dockerfiles for Go backend and Angular + Nginx frontend.
   - `docker-compose.yml` orchestrating PostgreSQL 16, Backend API, and Nginx Reverse Proxy.
