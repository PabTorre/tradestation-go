package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"tradestation-go"
	"github.com/sirupsen/logrus"
)

// handleOAuthCallback processes the OAuth callback with code and state
func handleOAuthCallback(w http.ResponseWriter, r *http.Request, client *tradestation.Client, code, state string) {
	// Check for OAuth errors
	q := r.URL.Query()
	if errParam := strings.TrimSpace(q.Get("error")); errParam != "" {
		description := strings.TrimSpace(q.Get("error_description"))
		message := errParam
		if description != "" {
			message = fmt.Sprintf("%s: %s", errParam, description)
		}
		logrus.Errorf("TradeStation authorization error: %s", message)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Authorization Failed</title></head><body><h2>Authorization Failed</h2><p>%s</p><script>setTimeout(function(){ window.close(); }, 3000);</script></body></html>`, html.EscapeString(message))
		return
	}
	
	// Validate code and state
	if code == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Authorization Failed</title></head><body><h2>Authorization Failed</h2><p>Missing authorization code.</p><script>setTimeout(function(){ window.close(); }, 3000);</script></body></html>`)
		return
	}
	
	if state == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Authorization Failed</title></head><body><h2>Authorization Failed</h2><p>Missing state parameter.</p><script>setTimeout(function(){ window.close(); }, 3000);</script></body></html>`)
		return
	}
	
	// Complete the OAuth flow
	logrus.Infof("Processing OAuth callback with code (length: %d) and state: %s", len(code), state)
	status, err := client.HandleOAuthCallback(code, state)
	if err != nil {
		logrus.Errorf("TradeStation authorization callback failed: %v", err)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Authorization Failed</title></head><body><h2>Authorization Failed</h2><p>%s</p><script>setTimeout(function(){ window.close(); }, 3000);</script></body></html>`, html.EscapeString(err.Error()))
		return
	}
	
	logrus.Infof("TradeStation authorization successful. Access token valid: %v, Refresh token present: %v", status.AccessTokenValid, status.RefreshTokenPresent)
	
	// Return success page
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	successHTML := `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Authorization Successful</title><style>body{font-family:sans-serif;text-align:center;padding:2rem;background:#f5f5f5;}h2{color:#4caf50;font-size:2rem;margin:1rem 0;}p{font-size:1.1rem;color:#666;}</style></head><body><h2>✓ Authorization Successful</h2><p>You can close this window and return to the application.</p><script>setTimeout(function(){ window.close(); if(window.opener){window.opener.location.reload();} }, 2000);</script></body></html>`
	fmt.Fprint(w, successHTML)
}

func main() {
	// Create TradeStation client (loads config from environment)
	client, err := tradestation.NewClient()
	if err != nil {
		logrus.Fatalf("Failed to create TradeStation client: %v", err)
	}

	// Setup HTTP server
	mux := http.NewServeMux()
	
	// Setup Swagger UI at /api/
	setupSwagger(mux)
	
	// API v1 endpoints
	apiV1 := http.NewServeMux()
	
	// Health check endpoint (non-versioned and versioned)
	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"service": "tradestation-go",
		})
	}
	mux.HandleFunc("/health", healthHandler)
	apiV1.HandleFunc("/health", healthHandler)
	
	// Status endpoint
	apiV1.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		authStatus := client.CurrentAuthStatus()
		json.NewEncoder(w).Encode(authStatus)
	})

	// Auth status endpoint
	apiV1.HandleFunc("/auth/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Call CheckAuth first to ensure tokens are refreshed if needed
		client.CheckAuth()
		authStatus := client.CurrentAuthStatus()
		json.NewEncoder(w).Encode(authStatus)
	})

	// Auth endpoint - GET shows page, POST initiates auth
	apiV1.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// GET request - show auth page
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			nav := renderNav("/auth")
			html := fmt.Sprintf(baseHTMLTemplate, "Authentication", nav, authPageContent)
			fmt.Fprint(w, html)
			return
		}
		
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		// POST request - handle auth initiation
		var req struct {
			Force        bool   `json:"force"`
			NoBrowser    bool   `json:"no_browser"`
			CallbackPort string `json:"callback_port"`
		}
		
		if r.Body != nil {
			defer r.Body.Close()
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "invalid request: %v"}`, err), http.StatusBadRequest)
				return
			}
		}
		
		if req.CallbackPort == "" {
			req.CallbackPort = "3000"
		}
		
		status, err := client.Authorize(r.Context(), tradestation.AuthOptions{
			Force:        req.Force,
			NoBrowser:    req.NoBrowser,
			CallbackPort: req.CallbackPort,
		})
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	})

	// Accounts endpoint - list all accounts
	apiV1.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		accounts, err := client.GetAccounts()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(accounts)
	})

	// Account balances endpoint - GET /api/v1/accounts/{id}/balances
	apiV1.HandleFunc("/accounts/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path[len("/accounts/"):]
		parts := strings.Split(path, "/")
		
		if len(parts) == 0 || parts[0] == "" {
			http.Error(w, `{"error": "account ID required"}`, http.StatusBadRequest)
			return
		}
		
		accountID := parts[0]
		
		// Get account to verify it exists
		account, err := client.GetAccount(accountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, accountID), http.StatusNotFound)
			return
		}
		
		// Handle different sub-paths
		if len(parts) == 1 {
			// /accounts/{id} - return raw JSON for debugging (existing behavior)
			resp, err := account.GetRawBODBalances()
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "getting raw balances: %v"}`, err), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(resp)
			return
		}
		
		// Handle /accounts/{id}/balances
		if len(parts) == 2 && parts[1] == "balances" {
			balance, err := account.GetBalances()
			if err != nil {
				// Fall back to BOD if current balances fail
				balance, err = account.GetBalancesBOD()
				if err != nil {
					http.Error(w, fmt.Sprintf(`{"error": "getting balances: %v"}`, err), http.StatusInternalServerError)
					return
				}
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(balance)
			return
		}
		
		// Handle /accounts/{id}/positions
		if len(parts) == 2 && parts[1] == "positions" {
			positions, err := account.GetPositions()
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "getting positions: %v"}`, err), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(positions)
			return
		}
		
		// Handle /accounts/{id}/positions/{symbol}
		if len(parts) == 3 && parts[1] == "positions" {
			symbol := strings.ToUpper(parts[2])
			positions, err := account.GetPositions()
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "getting positions: %v"}`, err), http.StatusInternalServerError)
				return
			}
			
			// Find the specific position
			for _, pos := range positions {
				if strings.ToUpper(pos.Symbol) == symbol {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(pos)
					return
				}
			}
			
			http.Error(w, fmt.Sprintf(`{"error": "position for symbol %s not found"}`, symbol), http.StatusNotFound)
			return
		}
		
		// Handle /accounts/{id}/orders
		if len(parts) == 2 && parts[1] == "orders" {
			orders, err := account.GetOrders()
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "getting orders: %v"}`, err), http.StatusInternalServerError)
				return
			}
			
			// Apply filters from query parameters
			filteredOrders := orders
			if statusFilter := r.URL.Query().Get("status"); statusFilter != "" {
				filtered := []*tradestation.Order{}
				for _, order := range filteredOrders {
					if string(order.Status) == statusFilter {
						filtered = append(filtered, order)
					}
				}
				filteredOrders = filtered
			}
			
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(filteredOrders)
			return
		}
		
		http.Error(w, `{"error": "invalid endpoint"}`, http.StatusNotFound)
	})
	
	// Orders endpoints
	// GET /api/v1/orders/{id} - Get order details
	// DELETE /api/v1/orders/{id} - Cancel order
	apiV1.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		orderID := r.URL.Path[len("/orders/"):]
		if orderID == "" {
			http.Error(w, `{"error": "order ID required"}`, http.StatusBadRequest)
			return
		}
		
		if r.Method == http.MethodGet {
			// Get all accounts to search for the order
			accounts, err := client.GetAccounts()
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "getting accounts: %v"}`, err), http.StatusInternalServerError)
				return
			}
			
			// Search for the order across all accounts
			for _, acctInfo := range accounts {
				account, err := client.GetAccount(acctInfo.AccountID)
				if err != nil {
					continue
				}
				orders, err := account.GetOrders()
				if err != nil {
					continue
				}
				for _, order := range orders {
					if order.OrderID == orderID {
						w.Header().Set("Content-Type", "application/json")
						json.NewEncoder(w).Encode(order)
						return
					}
				}
			}
			
			http.Error(w, fmt.Sprintf(`{"error": "order %s not found"}`, orderID), http.StatusNotFound)
			return
		}
		
		if r.Method == http.MethodDelete {
			// Get all accounts to find and cancel the order
			accounts, err := client.GetAccounts()
			if err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "getting accounts: %v"}`, err), http.StatusInternalServerError)
				return
			}
			
			// Search for the order and cancel it
			for _, acctInfo := range accounts {
				account, err := client.GetAccount(acctInfo.AccountID)
				if err != nil {
					continue
				}
				err = account.CancelOrder(orderID)
				if err == nil {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(map[string]string{"status": "cancelled", "order_id": orderID})
					return
				}
			}
			
			http.Error(w, fmt.Sprintf(`{"error": "order %s not found or could not be cancelled"}`, orderID), http.StatusNotFound)
			return
		}
		
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})
	
	// POST /api/v1/orders - Place single order
	apiV1.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req struct {
			AccountID string  `json:"account_id"`
			Symbol    string  `json:"symbol"`
			Quantity  int64   `json:"quantity"`
			OrderType string  `json:"order_type"` // MARKET, LIMIT, STOP, STOP_LIMIT
			Action    string  `json:"action"`     // BUY, SELL
			Price     *float64 `json:"price,omitempty"`
			StopPrice *float64 `json:"stop_price,omitempty"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid request: %v"}`, err), http.StatusBadRequest)
			return
		}
		
		if req.AccountID == "" {
			http.Error(w, `{"error": "account_id required"}`, http.StatusBadRequest)
			return
		}
		
		account, err := client.GetAccount(req.AccountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, req.AccountID), http.StatusNotFound)
			return
		}
		
		// Create order request
		orderReq := &tradestation.OrderRequest{
			AccountID:      req.AccountID,
			Symbol:         req.Symbol,
			Quantity:       req.Quantity,
			TradeAction:    tradestation.Action(req.Action),
			TimeInForceDur: tradestation.DAY,
		}
		
		// Set order type and price
		switch req.OrderType {
		case "MARKET":
			orderReq.OrderType = tradestation.MARKET
		case "LIMIT":
			if req.Price == nil {
				http.Error(w, `{"error": "price required for LIMIT orders"}`, http.StatusBadRequest)
				return
			}
			orderReq.OrderType = tradestation.LIMIT
			orderReq.LimitPrice = *req.Price
		case "STOP":
			if req.StopPrice == nil {
				http.Error(w, `{"error": "stop_price required for STOP orders"}`, http.StatusBadRequest)
				return
			}
			orderReq.OrderType = tradestation.STOP
			orderReq.StopPrice = *req.StopPrice
		case "STOP_LIMIT":
			if req.Price == nil || req.StopPrice == nil {
				http.Error(w, `{"error": "price and stop_price required for STOP_LIMIT orders"}`, http.StatusBadRequest)
				return
			}
			orderReq.OrderType = tradestation.STOP_LIMIT
			orderReq.LimitPrice = *req.Price
			orderReq.StopPrice = *req.StopPrice
		default:
			http.Error(w, fmt.Sprintf(`{"error": "invalid order_type: %s"}`, req.OrderType), http.StatusBadRequest)
			return
		}
		
		confirmation, err := account.PlaceOrder(orderReq)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "placing order: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(confirmation)
	})
	
	// POST /api/v1/orders/bracket - Place bracket order
	apiV1.HandleFunc("/orders/bracket", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req struct {
			AccountID string  `json:"account_id"`
			Symbol    string  `json:"symbol"`
			Quantity  int64   `json:"quantity"`
			Entry     float64 `json:"entry"`
			Stop      float64 `json:"stop"`
			Target    float64 `json:"target,omitempty"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid request: %v"}`, err), http.StatusBadRequest)
			return
		}
		
		if req.AccountID == "" {
			http.Error(w, `{"error": "account_id required"}`, http.StatusBadRequest)
			return
		}
		
		account, err := client.GetAccount(req.AccountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, req.AccountID), http.StatusNotFound)
			return
		}
		
		// Build bracket order - entry order + stop loss + optional target
		orders := []*tradestation.OrderRequest{
			{
				AccountID:      req.AccountID,
				OrderType:      tradestation.LIMIT,
				Symbol:         req.Symbol,
				Quantity:       req.Quantity,
				LimitPrice:     req.Entry,
				TradeAction:    tradestation.BUY,
				TimeInForceDur: tradestation.DAY,
			},
			{
				AccountID:      req.AccountID,
				OrderType:      tradestation.STOP,
				Symbol:         req.Symbol,
				Quantity:       req.Quantity,
				StopPrice:      req.Stop,
				TradeAction:    tradestation.SELL,
				TimeInForceDur: tradestation.DAY,
			},
		}
		
		// Add target if provided
		if req.Target > 0 {
			orders = append(orders, &tradestation.OrderRequest{
				AccountID:      req.AccountID,
				OrderType:      tradestation.LIMIT,
				Symbol:         req.Symbol,
				Quantity:       req.Quantity,
				LimitPrice:     req.Target,
				TradeAction:    tradestation.SELL,
				TimeInForceDur: tradestation.DAY,
			})
		}
		
		confirmations, err := account.PlaceGroupOrder(orders, tradestation.GroupOrderTypeBRK)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "placing bracket order: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(confirmations)
	})
	
	// POST /api/v1/orders/oco - Place OCO order
	apiV1.HandleFunc("/orders/oco", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req struct {
			AccountID string                      `json:"account_id"`
			Orders    []*tradestation.OrderRequest `json:"orders"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid request: %v"}`, err), http.StatusBadRequest)
			return
		}
		
		if req.AccountID == "" {
			http.Error(w, `{"error": "account_id required"}`, http.StatusBadRequest)
			return
		}
		
		if len(req.Orders) < 2 {
			http.Error(w, `{"error": "OCO orders require at least 2 orders"}`, http.StatusBadRequest)
			return
		}
		
		account, err := client.GetAccount(req.AccountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, req.AccountID), http.StatusNotFound)
			return
		}
		
		// Set account ID on all orders
		for _, order := range req.Orders {
			order.AccountID = req.AccountID
		}
		
		confirmations, err := account.PlaceGroupOrder(req.Orders, tradestation.GroupOrderTypeOCO)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "placing OCO order: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(confirmations)
	})
	
	// POST /api/v1/orders/confirm - Preview order cost and commission
	apiV1.HandleFunc("/orders/confirm", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var orderReq tradestation.OrderRequest
		if err := json.NewDecoder(r.Body).Decode(&orderReq); err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid order request: %v"}`, err), http.StatusBadRequest)
			return
		}
		
		if orderReq.AccountID == "" {
			http.Error(w, `{"error": "account_id required"}`, http.StatusBadRequest)
			return
		}
		
		account, err := client.GetAccount(orderReq.AccountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, orderReq.AccountID), http.StatusNotFound)
			return
		}
		
		confirm, err := account.ConfirmOrder(&orderReq)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "confirming order: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(confirm)
	})
	
	// POST /api/v1/orders/confirm-group - Preview group order costs
	apiV1.HandleFunc("/orders/confirm-group", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req struct {
			AccountID string                        `json:"account_id"`
			Orders    []*tradestation.OrderRequest `json:"orders"`
			Type      string                        `json:"type,omitempty"` // NORMAL, OCO, BRK
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid request: %v"}`, err), http.StatusBadRequest)
			return
		}
		
		if req.AccountID == "" {
			http.Error(w, `{"error": "account_id required"}`, http.StatusBadRequest)
			return
		}
		
		if len(req.Orders) == 0 {
			http.Error(w, `{"error": "orders array cannot be empty"}`, http.StatusBadRequest)
			return
		}
		
		account, err := client.GetAccount(req.AccountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, req.AccountID), http.StatusNotFound)
			return
		}
		
		groupType := tradestation.GroupOrderTypeNormal
		if req.Type != "" {
			groupType = tradestation.GroupOrderType(req.Type)
		}
		
		confirms, err := account.ConfirmGroupOrder(req.Orders, groupType)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "confirming group order: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"confirmations": confirms,
			"count":         len(confirms),
		})
	})
	
	// GET /api/v1/orders/historical - Get historical orders
	apiV1.HandleFunc("/orders/historical", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		accountID := r.URL.Query().Get("account_id")
		if accountID == "" {
			http.Error(w, `{"error": "account_id query parameter required"}`, http.StatusBadRequest)
			return
		}
		
		sinceStr := r.URL.Query().Get("since")
		if sinceStr == "" {
			http.Error(w, `{"error": "since query parameter required (format: YYYY-MM-DD)"}`, http.StatusBadRequest)
			return
		}
		
		since, err := time.Parse("2006-01-02", sinceStr)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid date format for since parameter: %v"}`, err), http.StatusBadRequest)
			return
		}
		
		orders, err := client.GetHistoricalOrders(accountID, since)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting historical orders: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"since":   sinceStr,
			"account_id": accountID,
			"orders":  orders,
			"count":   len(orders),
		})
	})
	
	// POST /api/v1/orders/group - Place normal group order (NORMAL type)
	apiV1.HandleFunc("/orders/group", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var req struct {
			AccountID string                        `json:"account_id"`
			Orders    []*tradestation.OrderRequest `json:"orders"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "invalid request: %v"}`, err), http.StatusBadRequest)
			return
		}
		
		if req.AccountID == "" {
			http.Error(w, `{"error": "account_id required"}`, http.StatusBadRequest)
			return
		}
		
		if len(req.Orders) == 0 {
			http.Error(w, `{"error": "orders array cannot be empty"}`, http.StatusBadRequest)
			return
		}
		
		account, err := client.GetAccount(req.AccountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, req.AccountID), http.StatusNotFound)
			return
		}
		
		orders, err := account.PlaceGroupOrder(req.Orders, tradestation.GroupOrderTypeNormal)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "placing group order: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"orders": orders,
			"count":  len(orders),
			"type":   "NORMAL",
		})
	})
	
	// DELETE /api/v1/orders/cancel-all - Cancel all open orders
	apiV1.HandleFunc("/orders/cancel-all", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		accountID := r.URL.Query().Get("account_id")
		if accountID == "" {
			http.Error(w, `{"error": "account_id query parameter required"}`, http.StatusBadRequest)
			return
		}
		
		account, err := client.GetAccount(accountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "retrieving account: %v"}`, err), http.StatusInternalServerError)
			return
		}
		if account == nil {
			http.Error(w, fmt.Sprintf(`{"error": "account %s not found"}`, accountID), http.StatusNotFound)
			return
		}
		
		orders, err := account.GetOrders()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting orders: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		canceled := 0
		failed := 0
		failedOrderIDs := []string{}
		
		for _, order := range orders {
			// Only cancel open orders (OPN, FPR, ACK statuses)
			status := string(order.Status)
			if status == "OPN" || status == "FPR" || status == "ACK" {
				err := account.CancelOrder(order.OrderID)
				if err != nil {
					failed++
					failedOrderIDs = append(failedOrderIDs, order.OrderID)
				} else {
					canceled++
				}
			}
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"canceled":        canceled,
			"failed":          failed,
			"total":           len(orders),
			"failed_order_ids": failedOrderIDs,
			"message":         fmt.Sprintf("Canceled %d orders, %d failed", canceled, failed),
		})
	})
	
	// Market Data endpoints
	// GET /api/v1/quotes/{symbol} - Get quote
	apiV1.HandleFunc("/quotes/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		symbol := r.URL.Path[len("/quotes/"):]
		if symbol == "" {
			http.Error(w, `{"error": "symbol required"}`, http.StatusBadRequest)
			return
		}
		
		quotes, err := client.GetQuotes([]string{symbol})
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting quote: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		if len(quotes) == 0 {
			http.Error(w, fmt.Sprintf(`{"error": "quote not found for symbol %s"}`, symbol), http.StatusNotFound)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(quotes[0])
	})
	
	// GET /api/v1/marketdata/bars/{symbol} - Get historical bars
	apiV1.HandleFunc("/marketdata/bars/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		symbol := r.URL.Path[len("/marketdata/bars/"):]
		if symbol == "" {
			http.Error(w, `{"error": "symbol required"}`, http.StatusBadRequest)
			return
		}
		
		// Parse query parameters
		unitStr := r.URL.Query().Get("unit")
		if unitStr == "" {
			unitStr = "Daily"
		}
		unit := tradestation.BarUnit(unitStr)
		
		// For Daily/Weekly/Monthly units, interval must be "1"
		// For Minute unit, interval can be 1, 5, 15, 30, 60
		intervalStr := r.URL.Query().Get("interval")
		if intervalStr == "" {
			if unit == tradestation.UNIT_MINUTE {
				intervalStr = "1"
			} else {
				intervalStr = "1" // Required for Daily/Weekly/Monthly
			}
		}
		
		// Validate interval for unit
		if unit != tradestation.UNIT_MINUTE && intervalStr != "1" {
			http.Error(w, fmt.Sprintf(`{"error": "interval must be \"1\" for %s unit"}`, unitStr), http.StatusBadRequest)
			return
		}
		
		interval := tradestation.BarInterval(intervalStr)
		
		var barsBack *int
		if barsBackStr := r.URL.Query().Get("barsback"); barsBackStr != "" {
			if val, err := strconv.Atoi(barsBackStr); err == nil {
				barsBack = &val
			}
		}
		
		var startDate *time.Time
		if startDateStr := r.URL.Query().Get("startdate"); startDateStr != "" {
			if parsed, err := time.Parse("2006-01-02", startDateStr); err == nil {
				startDate = &parsed
			}
		}
		if firstDateStr := r.URL.Query().Get("firstdate"); firstDateStr != "" {
			if parsed, err := time.Parse("2006-01-02", firstDateStr); err == nil {
				startDate = &parsed
			}
		}
		
		var endDate *time.Time
		if endDateStr := r.URL.Query().Get("enddate"); endDateStr != "" {
			if parsed, err := time.Parse("2006-01-02", endDateStr); err == nil {
				endDate = &parsed
			}
		}
		if lastDateStr := r.URL.Query().Get("lastdate"); lastDateStr != "" {
			if parsed, err := time.Parse("2006-01-02", lastDateStr); err == nil {
				endDate = &parsed
			}
		}
		
		// Default to 100 bars if neither barsBack nor startDate is specified
		if barsBack == nil && startDate == nil {
			defaultBarsBack := 100
			barsBack = &defaultBarsBack
		}
		
		// Return raw TradeStation format
		rawResponse, err := client.GetBarsRaw(symbol, interval, unit, barsBack, startDate, endDate)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting bars: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.Write(rawResponse)
	})
	
	// GET /api/v1/marketdata/symbols/{symbols} - Get symbol information (returns TradeStation format)
	apiV1.HandleFunc("/marketdata/symbols/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		symbolsStr := r.URL.Path[len("/marketdata/symbols/"):]
		if symbolsStr == "" {
			http.Error(w, `{"error": "symbols required (comma-separated)"}`, http.StatusBadRequest)
			return
		}
		
		symbols := strings.Split(symbolsStr, ",")
		for i := range symbols {
			symbols[i] = strings.TrimSpace(symbols[i])
		}
		
		// Return raw TradeStation format
		rawResponse, err := client.GetSymbolsRaw(symbols)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting symbol information: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.Write(rawResponse)
	})
	
	// GET /api/v1/marketdata/options/expirations/{underlying} - Get option expirations
	apiV1.HandleFunc("/marketdata/options/expirations/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		underlying := r.URL.Path[len("/marketdata/options/expirations/"):]
		if underlying == "" {
			http.Error(w, `{"error": "underlying symbol required"}`, http.StatusBadRequest)
			return
		}
		
		// Return raw TradeStation format
		rawResp, err := client.GetOptionExpirationsRaw(underlying)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting option expirations: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.Write(rawResp)
	})
	
	// GET /api/v1/marketdata/options/strikes/{underlying} - Get option strikes
	apiV1.HandleFunc("/marketdata/options/strikes/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		underlying := r.URL.Path[len("/marketdata/options/strikes/"):]
		if underlying == "" {
			http.Error(w, `{"error": "underlying symbol required"}`, http.StatusBadRequest)
			return
		}
		
		// Return raw TradeStation format
		rawResp, err := client.GetOptionStrikesRaw(underlying)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting option strikes: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.Write(rawResp)
	})
	
	// GET /api/v1/marketdata/options/spreadtypes - Get option spread types
	apiV1.HandleFunc("/marketdata/options/spreadtypes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		// Return raw TradeStation format
		rawResp, err := client.GetOptionSpreadTypesRaw()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "getting option spread types: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		w.Write(rawResp)
	})
	
	// Streaming endpoints (SSE)
	// GET /api/v1/stream/marketdata/quotes/{symbols} - Stream real-time quotes
	apiV1.HandleFunc("/stream/marketdata/quotes/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		symbolsStr := r.URL.Path[len("/stream/marketdata/quotes/"):]
		if symbolsStr == "" {
			http.Error(w, `{"error": "symbols required (comma-separated)"}`, http.StatusBadRequest)
			return
		}
		
		symbols := strings.Split(symbolsStr, ",")
		for i := range symbols {
			symbols[i] = strings.ToUpper(strings.TrimSpace(symbols[i]))
		}
		
		// Set up SSE headers
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		
		// Create quote service for streaming
		quoteSvc := tradestation.NewQuoteService(client)
		ctx := r.Context()
		
		// Subscribe to quote streams
		err := quoteSvc.Subscribe(ctx, symbols)
		if err != nil {
			logrus.Errorf("failed to subscribe to quote streams: %v", err)
			http.Error(w, fmt.Sprintf(`{"error": "subscribing to quote streams: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		// Send initial connection message
		fmt.Fprintf(w, "data: {\"event\":\"connected\",\"symbols\":%q}\n\n", symbols)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		
		// Poll for quote updates and send them as SSE events
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		
		for {
			select {
			case <-ctx.Done():
				fmt.Fprintf(w, "data: {\"event\":\"disconnected\"}\n\n")
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
				return
			case <-ticker.C:
				quotes := quoteSvc.GetQuotes(symbols)
				if len(quotes) > 0 {
					quotesJSON, err := json.Marshal(quotes)
					if err != nil {
						logrus.Errorf("failed to marshal quotes: %v", err)
						fmt.Fprintf(w, ": heartbeat\n\n")
					} else {
						fmt.Fprintf(w, "data: %s\n\n", string(quotesJSON))
					}
				} else {
					fmt.Fprintf(w, ": heartbeat\n\n")
				}
				if f, ok := w.(http.Flusher); ok {
					f.Flush()
				}
			}
		}
	})
	
	// GET /api/v1/stream/marketdata/bars/{symbol} - Stream real-time bars
	apiV1.HandleFunc("/stream/marketdata/bars/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		symbol := r.URL.Path[len("/stream/marketdata/bars/"):]
		if symbol == "" {
			http.Error(w, `{"error": "symbol required"}`, http.StatusBadRequest)
			return
		}
		symbol = strings.ToUpper(symbol)
		
		// Parse query parameters
		intervalStr := r.URL.Query().Get("interval")
		if intervalStr == "" {
			intervalStr = "1"
		}
		interval := tradestation.BarInterval(intervalStr)
		
		unitStr := r.URL.Query().Get("unit")
		if unitStr == "" {
			unitStr = "Minute"
		}
		unit := tradestation.BarUnit(unitStr)
		
		// Set up SSE headers
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		
		// Create bar stream service
		barStreamSvc := tradestation.NewBarStreamService(client)
		ctx := r.Context()
		
		// Subscribe to bar stream
		err := barStreamSvc.Subscribe(ctx, symbol, interval, unit)
		if err != nil {
			logrus.Errorf("failed to subscribe to bar stream for %s: %v", symbol, err)
			http.Error(w, fmt.Sprintf(`{"error": "subscribing to bar stream: %v"}`, err), http.StatusInternalServerError)
			return
		}
		
		// Send initial connection message
		fmt.Fprintf(w, "data: {\"event\":\"connected\",\"symbol\":\"%s\"}\n\n", symbol)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		
		// Poll for bar updates and send them as SSE events
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		
		// Track last bar sent to avoid sending exact duplicates
		var lastBarHash string = ""
		
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// Check if client is still connected before writing
				select {
				case <-ctx.Done():
					return
				default:
				}
				
				bar := barStreamSvc.GetLatestBar(symbol)
				if bar != nil {
					if bar.Close > 0 || bar.High > 0 || bar.Low > 0 || bar.Open > 0 {
						// Create a simple hash of the bar data to detect changes
						barHash := fmt.Sprintf("%.2f:%.2f:%.2f:%.2f:%d", 
							bar.Open, bar.High, bar.Low, bar.Close, int64(bar.Epoch))
						
						// Only send if bar data has changed
						if barHash != lastBarHash {
							lastBarHash = barHash
							barJSON, err := json.Marshal(bar)
							if err != nil {
								logrus.Errorf("failed to marshal bar: %v", err)
								continue
							}
							
							_, writeErr := fmt.Fprintf(w, "data: %s\n\n", string(barJSON))
							if writeErr != nil {
								logrus.Warnf("failed to write bar data to client: %v", writeErr)
								return
							}
							if f, ok := w.(http.Flusher); ok {
								f.Flush()
							}
						}
					}
				}
			}
		}
	})
	
	// Mount API v1 at /api/v1/
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", apiV1))

	// OAuth callback endpoint - handles the redirect from TradeStation
	mux.HandleFunc("/auth/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		
		// Check for OAuth errors
		if errParam := strings.TrimSpace(q.Get("error")); errParam != "" {
			description := strings.TrimSpace(q.Get("error_description"))
			message := errParam
			if description != "" {
				message = fmt.Sprintf("%s: %s", errParam, description)
			}
			logrus.Errorf("TradeStation authorization error: %s", message)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Authorization Failed</title></head><body><h2>Authorization Failed</h2><p>%s</p><script>setTimeout(function(){ window.close(); }, 3000);</script></body></html>`, html.EscapeString(message))
			return
		}
		
		// Get authorization code and state
		code := strings.TrimSpace(q.Get("code"))
		state := strings.TrimSpace(q.Get("state"))
		
		handleOAuthCallback(w, r, client, code, state)
	})

	// Auth endpoint
	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// GET request - show auth page or redirect to initiate auth
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			nav := renderNav("/auth")
			html := fmt.Sprintf(baseHTMLTemplate, "Authentication", nav, authPageContent)
			fmt.Fprint(w, html)
			return
		}
		
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		// POST request - handle auth initiation
		var req struct {
			Force        bool   `json:"force"`
			NoBrowser    bool   `json:"no_browser"`
			CallbackPort string `json:"callback_port"`
		}
		
		if r.Body != nil {
			defer r.Body.Close()
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, fmt.Sprintf(`{"error": "invalid request: %v"}`, err), http.StatusBadRequest)
				return
			}
		}
		
		// Use port 3000 for callback (same as main server)
		if req.CallbackPort == "" {
			req.CallbackPort = "3000"
		}
		
		status, err := client.Authorize(r.Context(), tradestation.AuthOptions{
			Force:        req.Force,
			NoBrowser:    req.NoBrowser,
			CallbackPort: req.CallbackPort,
		})
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	})

	// Root endpoint - Home page (but check for OAuth callback first)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if this is an OAuth callback (has code and state parameters)
		code := strings.TrimSpace(r.URL.Query().Get("code"))
		state := strings.TrimSpace(r.URL.Query().Get("state"))
		
		if code != "" && state != "" {
			// This is an OAuth callback - handle it
			handleOAuthCallback(w, r, client, code, state)
			return
		}
		
		// Otherwise, show home page
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		nav := renderNav("/")
		html := fmt.Sprintf(baseHTMLTemplate, "Home", nav, homePageContent)
		fmt.Fprint(w, html)
	})
	
	// Accounts page
	mux.HandleFunc("/accounts", func(w http.ResponseWriter, r *http.Request) {
		// Check if this is an API request (Accept header or query parameter)
		acceptHeader := r.Header.Get("Accept")
		isAPIRequest := strings.Contains(acceptHeader, "application/json") || r.URL.Query().Get("format") == "json"
		
		// If it's a GET request for the HTML page (not an API request)
		if r.Method == http.MethodGet && r.URL.Path == "/accounts" && !isAPIRequest {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			nav := renderNav("/accounts")
			html := fmt.Sprintf(baseHTMLTemplate, "Accounts", nav, accountsPageContent)
			fmt.Fprint(w, html)
			return
		}
		
		// Otherwise, handle as API endpoint
		w.Header().Set("Content-Type", "application/json")
		accounts, err := client.GetAccounts()
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(accounts)
	})
	
	// Positions page
	mux.HandleFunc("/positions", func(w http.ResponseWriter, r *http.Request) {
		// If it's a GET request without query params, show the page
		if r.Method == http.MethodGet && r.URL.Query().Get("account_id") == "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			nav := renderNav("/positions")
			html := fmt.Sprintf(baseHTMLTemplate, "Positions", nav, positionsPageContent)
			fmt.Fprint(w, html)
			return
		}
		
		// Otherwise, handle as API endpoint
		w.Header().Set("Content-Type", "application/json")
		accountID := r.URL.Query().Get("account_id")
		if accountID == "" {
			http.Error(w, `{"error": "account_id query parameter required"}`, http.StatusBadRequest)
			return
		}
		
		positions, err := client.GetPositions(accountID)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error": "%v"}`, err), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(positions)
	})
	
	// Orders page
	mux.HandleFunc("/orders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			nav := renderNav("/orders")
			html := fmt.Sprintf(baseHTMLTemplate, "Orders", nav, ordersPageContent)
			fmt.Fprint(w, html)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})
	
	// Market Data page
	mux.HandleFunc("/marketdata", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			nav := renderNav("/marketdata")
			html := fmt.Sprintf(baseHTMLTemplate, "Market Data", nav, marketDataPageContent)
			fmt.Fprint(w, html)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	// Get port from environment or default to 3000
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logrus.Infof("Starting tradestation-go server on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server exited")
}


