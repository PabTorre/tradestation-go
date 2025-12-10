package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"tradestation-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthEndpoint(t *testing.T) {
	client, err := tradestation.NewClient()
	require.NoError(t, err)

	mux := http.NewServeMux()
	apiV1 := http.NewServeMux()
	
	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"service": "tradestation-go",
		})
	}
	apiV1.HandleFunc("/health", healthHandler)
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))

	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
	
	var response map[string]string
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "tradestation-go", response["service"])
}

func TestAuthStatusEndpoint(t *testing.T) {
	client, err := tradestation.NewClient()
	require.NoError(t, err)

	mux := http.NewServeMux()
	apiV1 := http.NewServeMux()
	
	apiV1.HandleFunc("/auth/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		client.CheckAuth()
		authStatus := client.CurrentAuthStatus()
		json.NewEncoder(w).Encode(authStatus)
	})
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))

	req := httptest.NewRequest("GET", "/api/v1/auth/status", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
	
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Contains(t, response, "access_token_valid")
	assert.Contains(t, response, "requires_interaction")
}

func TestAuthEndpoint(t *testing.T) {
	client, err := tradestation.NewClient()
	require.NoError(t, err)

	mux := http.NewServeMux()
	apiV1 := http.NewServeMux()
	
	apiV1.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, "<html>Auth Page</html>")
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				Force        bool   `json:"force"`
				NoBrowser    bool   `json:"no_browser"`
				CallbackPort string `json:"callback_port"`
			}
			if r.Body != nil {
				defer r.Body.Close()
				json.NewDecoder(r.Body).Decode(&req)
			}
			if req.CallbackPort == "" {
				req.CallbackPort = "3000"
			}
			status, _ := client.Authorize(r.Context(), tradestation.AuthOptions{
				Force:        req.Force,
				NoBrowser:    req.NoBrowser,
				CallbackPort: req.CallbackPort,
			})
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(status)
		}
	})
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))

	// Test GET
	req := httptest.NewRequest("GET", "/api/v1/auth", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "text/html")

	// Test POST
	body := bytes.NewBufferString(`{"force": false, "no_browser": true, "callback_port": "3000"}`)
	req = httptest.NewRequest("POST", "/api/v1/auth", body)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

func TestAccountsEndpoint(t *testing.T) {
	client, err := tradestation.NewClient()
	require.NoError(t, err)

	mux := http.NewServeMux()
	apiV1 := http.NewServeMux()
	
	apiV1.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		accounts, err := client.GetAccounts()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(accounts)
	})
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))

	req := httptest.NewRequest("GET", "/api/v1/accounts", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	// May return error if not authenticated, but should return valid JSON
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

