# Installation Guide

## Option 1: Docker Compose (Recommended for Production)

```bash
cp .env.example .env
docker compose up -d --build
```

- Frontend: `http://localhost`
- Backend API Health: `http://localhost:8080/api/health`
- Default Admin Credentials: `admin@deploydock.local` / `admin123`

## Option 2: Local Development (Zero-Config Demo Mode)

### Backend
```bash
cd backend
go run ./cmd/server
```
If `DATABASE_URL` is not set, the server automatically starts in in-memory demo mode with seeded data and the default admin user.

### Frontend
```bash
cd frontend
npm install
npm start
```
Open `http://localhost:4200`.
