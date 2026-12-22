package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"deploydock/internal/api/middleware"
	"deploydock/internal/api/routes"
	"deploydock/internal/auth"
	"deploydock/internal/config"
	"deploydock/internal/containers"
	"deploydock/internal/database"
	"deploydock/internal/models"
	"deploydock/internal/repository"
)

func main() {
	cfg := config.Load()

	var store repository.Store
	if cfg.DatabaseURL != "" {
		db, err := database.Connect(cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("Database initialization failed: %v", err)
		}
		defer db.Close()
		log.Println("PostgreSQL connection established")

		if err := database.RunMigrations(db, "./migrations"); err != nil {
			log.Fatalf("Database migrations failed: %v", err)
		}
		log.Println("Database migrations completed")

		pgStore := repository.NewPostgresStore(db)
		seedDefaultAdmin(pgStore)
		store = pgStore
	} else {
		log.Println("DATABASE_URL not set; running with in-memory store (demo/dev mode)")
		store = repository.NewMemoryStore()
	}

	cm := containers.NewManager()
	if cm.IsDockerAvailable() {
		log.Println("Docker Engine detected")
	} else {
		log.Println("Docker Engine not detected; using simulated container runtime")
	}

	handler := middleware.CORS(cfg.AllowedOrigin, routes.New(store, cm, cfg.JWTSecret))

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("DeployDock API running on port %s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func seedDefaultAdmin(store repository.Store) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, err := store.CountUsers(ctx)
	if err != nil || count > 0 {
		return
	}

	hash, err := auth.HashPassword("admin123")
	if err != nil {
		return
	}

	_ = store.CreateUser(ctx, &models.User{
		Email:        "admin@deploydock.local",
		PasswordHash: hash,
		Name:         "Administrator",
		Role:         "admin",
	})
	log.Println("Seeded default admin user: admin@deploydock.local")
}
