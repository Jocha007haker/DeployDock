package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"deploydock/internal/containers"
	"deploydock/internal/repository"
)

func setupTestServer() http.Handler {
	store := repository.NewMemoryStore()
	cm := containers.NewManager()
	return New(store, cm, "test-jwt-secret")
}

func doReq(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEndToEndAPIWorkflow(t *testing.T) {
	h := setupTestServer()

	// 1. Health check is public
	res := doReq(t, h, http.MethodGet, "/api/health", "", nil)
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 on health, got %d", res.Code)
	}

	// 2. Protected route rejects unauthenticated requests
	res = doReq(t, h, http.MethodGet, "/api/dashboard", "", nil)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", res.Code)
	}

	// 3. Login with seeded admin
	res = doReq(t, h, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    "admin@deploydock.local",
		"password": "admin123",
	})
	if res.Code != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d: %s", res.Code, res.Body.String())
	}
	var loginPayload struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(res.Body.Bytes(), &loginPayload)
	if loginPayload.Token == "" {
		t.Fatal("expected non-empty JWT token")
	}
	tok := loginPayload.Token

	// 4. Dashboard & Monitoring & Network
	for _, ep := range []string{"/api/dashboard", "/api/monitoring", "/api/network", "/api/logs", "/api/notifications", "/api/settings", "/api/users"} {
		res = doReq(t, h, http.MethodGet, ep, tok, nil)
		if res.Code != http.StatusOK {
			t.Fatalf("GET %s failed with %d: %s", ep, res.Code, res.Body.String())
		}
	}

	// 5. Create, Deploy, and Delete an Application
	res = doReq(t, h, http.MethodPost, "/api/applications", tok, map[string]any{
		"name":           "billing-api",
		"description":    "Billing service",
		"repository_url": "https://github.com/example/billing-api",
		"branch":         "main",
		"port":           8099,
	})
	if res.Code != http.StatusCreated {
		t.Fatalf("create app failed: %d %s", res.Code, res.Body.String())
	}
	var createdApp struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(res.Body.Bytes(), &createdApp)

	res = doReq(t, h, http.MethodPost, "/api/applications/"+createdApp.ID+"/deploy", tok, nil)
	if res.Code != http.StatusCreated {
		t.Fatalf("deploy app failed: %d %s", res.Code, res.Body.String())
	}

	res = doReq(t, h, http.MethodDelete, "/api/applications/"+createdApp.ID, tok, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("delete app failed: %d", res.Code)
	}

	// 6. Containers & Backups
	res = doReq(t, h, http.MethodGet, "/api/containers", tok, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("list containers failed: %d", res.Code)
	}

	res = doReq(t, h, http.MethodPost, "/api/backups", tok, map[string]string{
		"name":        "test-snapshot.tar.gz",
		"backup_type": "manual",
	})
	if res.Code != http.StatusCreated {
		t.Fatalf("create backup failed: %d", res.Code)
	}
}
