package main

import (
	"deploydock/internal/api/middleware"
	"deploydock/internal/api/routes"
	"deploydock/internal/config"
	"deploydock/internal/database"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()

	handler := middleware.CORS(cfg.AllowedOrigin, routes.New())

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	log.Printf("DeployDock API running on port %s", cfg.Port)
	log.Println("PostgreSQL connection established")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
