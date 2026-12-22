# DeployDock

**Deployment Manager — Manage. Deploy. Monitor.**

DeployDock is a self-hosted deployment and infrastructure management platform designed to simplify application deployments, Docker container management, server monitoring, logging, and backup operations through a centralized web dashboard.

The project aims to provide developers and system administrators with a unified environment to manage their applications and infrastructure without relying entirely on manual terminal operations.

---

## Project Status

**Status:** In Development  
**Version:** 0.1.0  
**Project Type:** Full Stack / DevOps / Infrastructure Management  
**License:** MIT

---

## Overview

DeployDock provides a centralized interface for managing applications and infrastructure running on a server.

The platform is designed around a modular architecture, combining a web dashboard with a backend responsible for communicating with the host infrastructure.

### Main Objectives

- Simplify application deployment.
- Manage Docker containers.
- Monitor server resources.
- Centralize application logs.
- Automate deployment workflows.
- Manage application backups.
- Maintain deployment history.
- Provide a secure infrastructure management interface.

---

## Features

The following features represent the planned project scope. Availability depends on the development stage.

### 1. Dashboard
- Application statistics.
- Container statistics.
- CPU usage monitoring.
- RAM usage monitoring.
- Disk usage monitoring.
- Server uptime.
- Service health status.
- Recent activity.

### 2. Application Manager
- Register applications.
- Edit application configurations.
- Remove registered applications.
- Connect Git repositories.
- Configure deployment branches.
- Associate Docker Compose configurations.
- View application status.
- Review deployment history.

### 3. Container Manager
- List Docker containers.
- Inspect container information.
- View container status.
- Start and stop containers.
- Restart containers.
- Inspect Docker images.
- View published ports.
- Access container logs.

### 4. Deployment Manager
- Manual deployments.
- Automated deployment workflows.
- Docker image builds.
- Docker Compose integration.
- Deployment status tracking.
- Deployment history.
- Health checks.
- Deployment failure reporting.
- Controlled rollback support.

### 5. Monitoring System
- CPU monitoring.
- Memory monitoring.
- Disk monitoring.
- Network statistics.
- Container resource usage.
- Service availability.
- Historical performance metrics.

### 6. Logs Manager
- Application logs.
- Container logs.
- Backend logs.
- Log filtering.
- Error classification.
- Date-based searches.
- Log export.

### 7. Backup Manager
- Manual backups.
- Scheduled backups.
- Backup history.
- Backup integrity verification.
- Backup restoration.
- Database backup management.

### 8. Security
- Authentication.
- Session management.
- Role-based access control.
- Administrative action history.
- Configuration validation.
- Secret management.
- Restricted infrastructure operations.

---

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Backend development |
| Angular | Frontend framework |
| TypeScript | Frontend programming |
| RxJS | Reactive programming |
| HTML5 | Application structure |
| CSS3 | Interface styling |
| Docker | Container management |
| Docker Compose | Application orchestration |
| Nginx | Reverse proxy |
| SQLite | Database |
| Bash | Automation scripts |
| Git | Version control |
| GitHub Actions | CI/CD |

---

## Architecture

DeployDock follows a modular client-server architecture.

```text
                  DEPLOYDOCK
                       |
              Angular Frontend
                       |
                   REST API
                       |
                  Go Backend
                       |
          +------------+------------+
          |            |            |
       Docker       SQLite        Nginx
       Engine       Database      Proxy
          |
    Managed Services
          |
    Server Infrastructure
```

### Frontend

The Angular application provides the management interface, including dashboards, application management, deployment controls, monitoring, and configuration.

### Backend

The Go backend handles API requests, authentication, business logic, infrastructure operations, and communication with Docker Engine.

### Infrastructure

Docker and Docker Compose handle application containers, while Nginx provides reverse proxy functionality.

SQLite stores application metadata, deployment history, and other internal information.

---

## Project Structure

```text
DeployDock/
│
├── frontend/
│   └── src/
│       └── app/
│
├── backend/
│   ├── cmd/
│   ├── internal/
│   └── migrations/
│
├── infrastructure/
│   ├── docker/
│   ├── nginx/
│   └── compose/
│
├── scripts/
│
├── .github/
│   └── workflows/
│
├── docs/
│
├── .env.example
├── .gitignore
├── docker-compose.yml
├── LICENSE
└── README.md
```

---

## Requirements

The planned deployment environment includes:

- Linux server.
- Docker Engine.
- Docker Compose.
- Go.
- Node.js and npm.
- Angular CLI.
- Git.
- Nginx.

Additional requirements may be introduced as development progresses.

---

## Installation

**Note:** Installation instructions will be finalized when the initial functional release is available.

### 1. Clone the repository

```bash
git clone https://github.com/Jocha007haker/DeployDock.git

cd DeployDock
```

### 2. Configure environment variables

```bash
cp .env.example .env
```

Configure the required environment variables before starting the services.

### 3. Start development

Frontend:

```bash
cd frontend
npm install
npm start
```

Backend:

```bash
cd backend
go mod download
go run ./cmd/server
```

The commands above describe the intended development workflow and will be adjusted to match the actual implementation.

---

## Development Roadmap

| Version | Planned Features |
|---|---|
| 0.1.0 | Initial project structure |
| 0.2.0 | Frontend and backend integration |
| 0.3.0 | Dashboard and application management |
| 0.4.0 | Docker integration |
| 0.5.0 | Deployment management |
| 0.6.0 | Monitoring and logging |
| 0.7.0 | Backup management |
| 0.8.0 | Authentication and security |
| 0.9.0 | CI/CD and integration testing |
| 1.0.0 | Initial stable release |

---

## Security

DeployDock is designed to manage infrastructure operations, therefore security is a core development priority.

Planned security measures include:

- Authentication and authorization.
- Restricted administrative operations.
- Input validation.
- Secure configuration management.
- Protection of sensitive environment variables.
- Administrative activity logging.
- Restricted Docker access.
- Validation of deployment configurations.

DeployDock must never expose unrestricted host command execution through its public API.

---

## Future Improvements

Potential improvements include:

- Multi-server management.
- Advanced monitoring.
- MySQL support.
- Notification integrations.
- Deployment scheduling.
- Advanced access control.
- Additional CI/CD integrations.
- Extended backup management.
- Infrastructure health reports.

---

## Contributing

Contributions, bug reports, and suggestions are welcome.

If you want to contribute:

1. Fork the repository.
2. Create a feature branch.
3. Implement your changes.
4. Test your implementation.
5. Submit a pull request.

Please provide clear descriptions of changes and their expected behavior.

---

## License

This project is licensed under the MIT License.

See the `LICENSE` file for details.

---

## Author

**Josué Ocañas Chávez**

Alias: **Jocha007haker**

Developer: DevJosue
Website: https://devjosue.dev

GitHub: https://github.com/Jocha007haker