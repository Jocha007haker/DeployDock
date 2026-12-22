package routes

import (
	"net/http"

	"deploydock/internal/api/handlers"
)

func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", handlers.Health)
	return mux
}
