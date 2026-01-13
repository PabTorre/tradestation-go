package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tradestation-go"
	"github.com/spf13/viper"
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

func TestAccountsEndpoint_AuthenticationRequired(t *testing.T) {
	// Setup viper with test configuration
	viper.Set("auth.apikey", "test-api-key")
	viper.Set("auth.callback_port", "3000")
	viper.Set("auth.offline_access", false)
	viper.Set("sim", "https://sim-api.tradestation.com")
	viper.Set("mode", "sim")

	client, err := tradestation.NewClient()
	require.NoError(t, err)

	mux := http.NewServeMux()
	apiV1 := http.NewServeMux()
	
	apiV1.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		accounts, err := client.GetAccounts()
		if err != nil {
			// Check if this is an authentication required error
			var authErr *tradestation.AuthenticationRequiredError
			if errors.As(err, &authErr) {
				formatAuthErrorResponse(w, authErr)
				return
			}
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(accounts)
	})
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))

	req := httptest.NewRequest("GET", "/api/v1/accounts", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	// Verify 401 status code
	assert.Equal(t, http.StatusUnauthorized, w.Code, "expected 401 Unauthorized status")
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")

	// Parse response body
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err, "response should be valid JSON")

	// Verify error fields
	assert.Equal(t, "authentication_required", response["error"], "error field should be 'authentication_required'")
	assert.Contains(t, response, "error_description", "response should contain error_description")
	assert.Contains(t, response, "auth_url", "response should contain auth_url")

	// Verify auth_url is present and valid
	authURL, ok := response["auth_url"].(string)
	require.True(t, ok, "auth_url should be a string")
	assert.NotEmpty(t, authURL, "auth_url should not be empty")
	assert.True(t, strings.HasPrefix(authURL, "https://signin.tradestation.com/authorize"), 
		"auth_url should start with TradeStation authorization URL")
	
	// Verify auth_url contains required OAuth2 parameters
	assert.Contains(t, authURL, "response_type=code", "auth_url should contain response_type parameter")
	assert.Contains(t, authURL, "client_id=", "auth_url should contain client_id parameter")
	assert.Contains(t, authURL, "redirect_uri=", "auth_url should contain redirect_uri parameter")
	assert.Contains(t, authURL, "state=", "auth_url should contain state parameter")
	assert.Contains(t, authURL, "scope=", "auth_url should contain scope parameter")
	assert.Contains(t, authURL, "audience=https://api.tradestation.com", "auth_url should contain audience parameter")
}

// formatAuthErrorResponse formats an AuthenticationRequiredError as an HTTP 401 JSON response.
// This is a copy of the function from main.go for testing purposes.
func formatAuthErrorResponse(w http.ResponseWriter, authErr *tradestation.AuthenticationRequiredError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	response := map[string]string{
		"error":             "authentication_required",
		"error_description": "Authentication is required to access this resource",
		"auth_url":          authErr.AuthorizationURL,
	}
	json.NewEncoder(w).Encode(response)
}
