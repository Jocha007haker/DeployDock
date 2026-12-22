package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"deploydock/internal/api/middleware"
	"deploydock/internal/auth"
	"deploydock/internal/models"
	"deploydock/internal/repository"
	"deploydock/pkg/response"
)

type AuthHandler struct {
	store     repository.Store
	jwtSecret string
}

func NewAuthHandler(store repository.Store, jwtSecret string) *AuthHandler {
	return &AuthHandler{store: store, jwtSecret: jwtSecret}
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  models.User `json:"user"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}

	user, err := h.store.GetUserByEmail(r.Context(), strings.TrimSpace(req.Email))
	if err != nil || !auth.VerifyPassword(req.Password, user.PasswordHash) {
		response.Error(w, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
		return
	}

	token, err := auth.GenerateToken(h.jwtSecret, user.ID, user.Email, user.Name, user.Role, 24*time.Hour)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "token_error", "Failed to generate token")
		return
	}

	_ = h.store.CreateLog(r.Context(), &models.LogEntry{
		Source:  "auth",
		Level:   "INFO",
		Message: "User signed in: " + user.Email,
	})

	response.JSON(w, http.StatusOK, authResponse{Token: token, User: *user})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid_request", "Invalid JSON payload")
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	if req.Email == "" || req.Name == "" || len(req.Password) < 6 {
		response.Error(w, http.StatusBadRequest, "validation_error", "Name, valid email, and password (min 6 chars) are required")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	role := "user"
	if count, _ := h.store.CountUsers(r.Context()); count == 0 {
		role = "admin"
	}

	user := &models.User{
		Email:        req.Email,
		PasswordHash: hash,
		Name:         req.Name,
		Role:         role,
	}
	if err := h.store.CreateUser(r.Context(), user); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			response.Error(w, http.StatusConflict, "conflict", "Email already registered")
			return
		}
		response.Error(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	token, err := auth.GenerateToken(h.jwtSecret, user.ID, user.Email, user.Name, user.Role, 24*time.Hour)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "token_error", "Failed to generate token")
		return
	}

	response.JSON(w, http.StatusCreated, authResponse{Token: token, User: *user})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := middleware.ClaimsFromContext(r.Context())
	if claims == nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized", "No authenticated user")
		return
	}
	user, err := h.store.GetUserByID(r.Context(), claims.Sub)
	if err != nil {
		response.Error(w, http.StatusNotFound, "not_found", "User not found")
		return
	}
	response.JSON(w, http.StatusOK, user)
}
