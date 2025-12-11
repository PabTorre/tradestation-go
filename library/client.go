package tradestation

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Client struct {
	api       *API
	config    *Config
	accountID string
	lastAuth  *AuthStatus
}

// defaultCallbackPort is defined in auth.go

type apiAccount struct {
	account *Account
}

func (a *apiAccount) AccountID() string {
	if a.account == nil {
		return ""
	}
	return a.account.AccountID
}

func (a *apiAccount) Alias() string {
	if a.account == nil {
		return ""
	}
	return a.account.Alias
}

func (a *apiAccount) AccountType() string {
	if a.account == nil {
		return ""
	}
	return a.account.AccountType
}

func (a *apiAccount) GetBalances(ctx context.Context) (*Balance, error) {
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	if a.account == nil {
		return nil, errors.New("nil tradestation account")
	}
	return a.account.GetBalances()
}

func (a *apiAccount) GetPositions(ctx context.Context) ([]*Position, error) {
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	if a.account == nil {
		return nil, errors.New("nil tradestation account")
	}
	return a.account.GetPositions()
}

func (a *apiAccount) GetOrders(ctx context.Context) ([]*Order, error) {
	if ctx != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
	}
	if a.account == nil {
		return nil, errors.New("nil tradestation account")
	}
	return a.account.GetOrders()
}

// Account and Position types are defined in brokerage.go
// OrderRequest type is defined in order.go

// BracketOrderRequest is a simplified request for bracket orders
type BracketOrderRequest struct {
	Symbol   string
	Quantity int64
	Entry    float64
	Stop     float64
	Target   float64
}

// AccountInfo is a simplified account information structure
type AccountInfo struct {
	AccountID    string
	AccountType  string
	BuyingPower  float64
	CashBalance  float64
	AccountValue float64
}

// PositionInfo is a simplified position information structure
type PositionInfo struct {
	Symbol       string
	Quantity     int64
	AveragePrice float64
	CurrentPrice float64
}

type OrderResult struct {
	OrderID     string
	Status      string
	FilledPrice float64
	FilledQty   int
	Message     string
}

// AuthOptions controls how TradeStation authorization is performed.
type AuthOptions struct {
	Force        bool
	NoBrowser    bool
	CallbackPort string
}

// AuthStatus reports the current authorization state.
type AuthStatus struct {
	AccessTokenExpiresAt        time.Time `json:"access_token_expires_at,omitempty"`
	AccessTokenValid            bool      `json:"access_token_valid"`
	AccessTokenSecondsRemaining int64     `json:"access_token_seconds_remaining,omitempty"`
	AccessTokenLastUpdate       time.Time `json:"access_token_last_update,omitempty"`
	RefreshTokenPresent         bool      `json:"refresh_token_present"`
	RefreshTokenLastUpdate      time.Time  `json:"refresh_token_last_update,omitempty"`
	RefreshTokenExpiresAt       *time.Time `json:"refresh_token_expires_at,omitempty"`
	AuthorizationURL            string    `json:"authorization_url,omitempty"`
	RequiresInteraction         bool      `json:"requires_interaction"`
}

func NewClient() (*Client, error) {
	cfg, err := NewConfigFromEnv()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	if err := configureTradeStation(cfg); err != nil {
		return nil, err
	}

	api := New()

	return &Client{
		api:       api,
		config:    cfg,
		accountID: cfg.TradeStationAccountID,
		lastAuth:  nil,
	}, nil
}

// Authorize ensures valid TradeStation credentials, optionally forcing a re-auth flow.
func (c *Client) Authorize(ctx context.Context, opts AuthOptions) (*AuthStatus, error) {
	if opts.CallbackPort != "" {
		viper.Set("auth.callback_port", sanitizeCallbackPort(opts.CallbackPort))
	}
	viper.Set("auth.open_browser", !opts.NoBrowser)

	if opts.Force {
		stateFile := viper.GetString("state_file")
		if stateFile != "" {
			if err := os.Remove(stateFile); err != nil && !errors.Is(err, os.ErrNotExist) {
				logrus.Warnf("unable to remove state file %s: %v", stateFile, err)
			}
		}
		viper.Set("auth.refresh_token", "")
		c.api.ResetAuthState()
	}

	c.api.ClearAuthURL()
	c.api.CheckAuth()

	status := c.buildAuthStatus()
	if authURL := c.api.LastAuthURL(); authURL != "" {
		status.AuthorizationURL = authURL
		status.RequiresInteraction = true
	}
	if !status.RequiresInteraction && !status.AccessTokenValid {
		status.RequiresInteraction = true
	}

	c.lastAuth = status
	return status, nil
}

// CheckAuth ensures the access token is valid, refreshing it if necessary.
func (c *Client) CheckAuth() {
	if c.api != nil {
		c.api.CheckAuth()
	}
}

// CurrentAuthStatus reports the latest known authorization state without initiating refresh.
func (c *Client) CurrentAuthStatus() *AuthStatus {
	status := c.buildAuthStatus()
	if authURL := c.api.LastAuthURL(); authURL != "" {
		status.AuthorizationURL = authURL
		status.RequiresInteraction = true
	}
	if !status.RequiresInteraction && !status.AccessTokenValid {
		status.RequiresInteraction = true
	}
	c.lastAuth = status
	return status
}

// HandleOAuthCallback finalizes the TradeStation OAuth exchange when the user is redirected back.
func (c *Client) HandleOAuthCallback(code, state string) (*AuthStatus, error) {
	if err := c.api.CompleteAuthorization(code, state); err != nil {
		return nil, fmt.Errorf("completing TradeStation authorization: %w", err)
	}
	// Record when we got a refresh token (initial auth or when refresh token is updated)
	token := c.api.Token()
	if token != nil && token.RefreshToken != "" && token.RefreshToken != "EOF" {
		now := time.Now()
		viper.Set("auth.refresh_token_obtained_at", now.Format(time.RFC3339))
		// Store the refresh token value so buildAuthStatus knows it hasn't changed
		viper.Set("auth.last_refresh_token_value", token.RefreshToken)
		// Also update access token last update since we just got new tokens
		viper.Set("auth.access_token_last_update", now.Format(time.RFC3339))
	}
	status := c.buildAuthStatus()
	c.lastAuth = status
	return status, nil
}

func (c *Client) buildAuthStatus() *AuthStatus {
	status := &AuthStatus{}
	token := c.api.Token()
	if token == nil {
		status.RequiresInteraction = true
		return status
	}

	// Track refresh token information
	// Use viper as source of truth since external package updates it directly
	currentRefreshToken := viper.GetString("auth.refresh_token")
	if currentRefreshToken == "" {
		// Fallback to token object if viper doesn't have it
		currentRefreshToken = token.RefreshToken
	}
	
	if currentRefreshToken != "" && currentRefreshToken != "EOF" {
		status.RefreshTokenPresent = true
		
		// Detect if refresh token changed by comparing with what we last stored
		// The external package updates viper directly, so we compare viper values
		lastRefreshToken := viper.GetString("auth.last_refresh_token_value")
		refreshTokenChanged := lastRefreshToken == "" || lastRefreshToken != currentRefreshToken
		
		if refreshTokenChanged {
			// Refresh token was updated (either from OAuth callback or refreshAuth), record the time
			now := time.Now()
			viper.Set("auth.refresh_token_obtained_at", now.Format(time.RFC3339))
			viper.Set("auth.last_refresh_token_value", currentRefreshToken)
			status.RefreshTokenLastUpdate = now
		} else {
			// Read when refresh token was obtained
			if refreshTokenObtainedStr := viper.GetString("auth.refresh_token_obtained_at"); refreshTokenObtainedStr != "" {
				if refreshTokenObtained, err := time.Parse(time.RFC3339, refreshTokenObtainedStr); err == nil {
					status.RefreshTokenLastUpdate = refreshTokenObtained
				}
			}
			// If we have a refresh token but no timestamp stored, set it now
			// This handles the case where we loaded an existing refresh token
			if status.RefreshTokenLastUpdate.IsZero() {
				now := time.Now()
				viper.Set("auth.refresh_token_obtained_at", now.Format(time.RFC3339))
				status.RefreshTokenLastUpdate = now
			}
		}
		
		// Try to parse refresh token expiration if it's a JWT
		if refreshTokenParsed, err := jwt.Parse([]byte(currentRefreshToken), jwt.WithVerify(false)); err == nil {
			if refreshExp := refreshTokenParsed.Expiration(); !refreshExp.IsZero() {
				status.RefreshTokenExpiresAt = &refreshExp
			}
		}
	}

	if token.AccessToken == "" {
		status.RequiresInteraction = true
		return status
	}

	// Track access token information
	parsed, err := jwt.Parse([]byte(token.AccessToken), jwt.WithVerify(false))
	if err != nil {
		logrus.Warnf("unable to parse TradeStation access token: %v", err)
		return status
	}

	exp := parsed.Expiration()
	if !exp.IsZero() {
		status.AccessTokenExpiresAt = exp
		remaining := time.Until(exp)
		status.AccessTokenSecondsRemaining = int64(remaining.Seconds())
		if status.AccessTokenSecondsRemaining < 0 {
			status.AccessTokenSecondsRemaining = 0
		}
		if remaining > 0 {
			status.AccessTokenValid = true
		}
		
		// Track when access token was last updated
		// Compare current expiration with last known expiration to detect refreshes
		lastExpStr := viper.GetString("auth.last_access_token_expires_at")
		accessTokenWasRefreshed := false
		
		if lastExpStr != "" {
			if lastExp, err := time.Parse(time.RFC3339, lastExpStr); err == nil {
				// If expiration changed, access token was refreshed
				if !exp.Equal(lastExp) {
					accessTokenWasRefreshed = true
					now := time.Now()
					viper.Set("auth.access_token_last_update", now.Format(time.RFC3339))
					status.AccessTokenLastUpdate = now
				}
			}
		} else {
			// First time tracking this access token, set update time to now
			accessTokenWasRefreshed = true
			now := time.Now()
			viper.Set("auth.access_token_last_update", now.Format(time.RFC3339))
			status.AccessTokenLastUpdate = now
		}
		
		// Store current expiration for next comparison
		viper.Set("auth.last_access_token_expires_at", exp.Format(time.RFC3339))
		
		// If we didn't detect a refresh, load the stored last update time
		if !accessTokenWasRefreshed {
			if accessTokenUpdateStr := viper.GetString("auth.access_token_last_update"); accessTokenUpdateStr != "" {
				if accessTokenUpdate, err := time.Parse(time.RFC3339, accessTokenUpdateStr); err == nil {
					status.AccessTokenLastUpdate = accessTokenUpdate
				}
			}
		}
	}

	if !status.AccessTokenValid && !status.RefreshTokenPresent {
		status.RequiresInteraction = true
	}
	return status
}

func configureTradeStation(cfg *Config) error {
	viper.Set("sim", "https://sim.api.tradestation.com/v3")
	viper.Set("live", "https://api.tradestation.com/v3")
	mode := "sim"
	if !cfg.IsSimulation() {
		mode = "live"
		logrus.Warn("Using TradeStation LIVE environment - REAL MONEY")
	} else {
		logrus.Info("Using TradeStation SIM environment")
	}
	viper.Set("mode", mode)

	keyFile, err := ensureEncryptionKey(os.Getenv("TRADESTATION_KEY_FILE"))
	if err != nil {
		return fmt.Errorf("ensuring encryption key: %w", err)
	}
	viper.Set("auth.key_file", keyFile)

	encryptedKey := EncryptAES(cfg.TradeStationAPIKey)
	if encryptedKey == "" {
		return errors.New("failed to encrypt TradeStation API key; check TRADESTATION_KEY_FILE")
	}
	viper.Set("auth.apikey", encryptedKey)

	encryptedSecret := EncryptAES(cfg.TradeStationSecret)
	if encryptedSecret == "" {
		return errors.New("failed to encrypt TradeStation API secret; check TRADESTATION_KEY_FILE")
	}
	viper.Set("auth.secret", encryptedSecret)

	stateFile := os.Getenv("TRADESTATION_STATE_FILE")
	if stateFile == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			stateFile = filepath.Join(home, ".tradestation", "state.enc")
		} else {
			stateFile = filepath.Join(os.TempDir(), "tradestation_state.enc")
		}
	}
	if err := ensureDir(filepath.Dir(stateFile)); err != nil {
		return fmt.Errorf("creating state dir: %w", err)
	}
	viper.Set("state_file", stateFile)
	viper.Set("auth.offline_access", true)
	viper.Set("debug", strings.EqualFold(os.Getenv("TRADESTATION_DEBUG"), "true"))

	callbackPort := sanitizeCallbackPort(os.Getenv("OAUTH2_CALLBACK_PORT"))
	viper.Set("auth.callback_port", callbackPort)

	if refreshToken := os.Getenv("TRADESTATION_REFRESH_TOKEN"); refreshToken != "" {
		viper.Set("auth.refresh_token", refreshToken)
	}

	noBrowser := strings.EqualFold(os.Getenv("TRADESTATION_NO_BROWSER"), "true")
	viper.Set("auth.open_browser", !noBrowser)

	return nil
}

func ensureDir(path string) error {
	if path == "" || path == "." {
		return nil
	}
	return os.MkdirAll(path, 0o700)
}

func ensureEncryptionKey(explicitPath string) (string, error) {
	var keyPath string
	if strings.TrimSpace(explicitPath) != "" {
		keyPath = explicitPath
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("determining user home: %w", err)
		}
		keyPath = filepath.Join(home, ".tradestation", "key.bin")
	}

	if err := ensureDir(filepath.Dir(keyPath)); err != nil {
		return "", fmt.Errorf("creating key directory: %w", err)
	}

	if _, err := os.Stat(keyPath); err == nil {
		return keyPath, nil
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return "", fmt.Errorf("generating encryption key: %w", err)
	}

	if err := os.WriteFile(keyPath, key, 0o600); err != nil {
		return "", fmt.Errorf("writing encryption key %s: %w", keyPath, err)
	}

	return keyPath, nil
}

func sanitizeCallbackPort(port string) string {
	port = strings.TrimSpace(port)
	port = strings.TrimPrefix(port, ":")
	if port == "" {
		return defaultCallbackPort
	}
	if _, err := strconv.Atoi(port); err != nil {
		logrus.Warnf("invalid OAuth callback port %q, defaulting to %s", port, defaultCallbackPort)
		return defaultCallbackPort
	}
	return port
}

func (c *Client) Accounts(ctx context.Context) ([]BrokerageAccount, error) {
	accounts, err := c.api.GetAccounts()
	if err != nil {
		return nil, fmt.Errorf("getting accounts: %w", err)
	}

	result := make([]BrokerageAccount, 0, len(accounts))
	for _, acct := range accounts {
		if acct == nil {
			continue
		}
		result = append(result, &apiAccount{account: acct})
	}
	return result, nil
}

func (c *Client) GetAccounts() ([]AccountInfo, error) {
	accounts, err := c.api.GetAccounts()
	if err != nil {
		return nil, fmt.Errorf("getting accounts: %w", err)
	}

	result := make([]AccountInfo, 0, len(accounts))
	for _, acct := range accounts {
		if acct == nil {
			continue
		}
		balance, err := acct.GetBalances()
		if err != nil {
			return nil, fmt.Errorf("getting balances for account %s: %w", acct.AccountID, err)
		}
		result = append(result, AccountInfo{
			AccountID:    acct.AccountID,
			AccountType:  acct.AccountType,
			BuyingPower:  balance.BuyingPower,
			CashBalance:  balance.CashBalance,
			AccountValue: balance.Equity,
		})
	}

	return result, nil
}

func (c *Client) GetPositions(accountID string) ([]PositionInfo, error) {
	account, err := c.api.GetAccount(accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", accountID)
	}

	positions, err := account.GetPositions()
	if err != nil {
		return nil, fmt.Errorf("getting positions: %w", err)
	}

	result := make([]PositionInfo, 0, len(positions))
	for _, pos := range positions {
		if pos == nil {
			continue
		}
		current := pos.MarkToMarketPrice
		if current == 0 {
			current = pos.Last
		}
		if current == 0 {
			current = pos.AveragePrice
		}
		result = append(result, PositionInfo{
			Symbol:       pos.Symbol,
			Quantity:     pos.Quantity,
			AveragePrice: pos.AveragePrice,
			CurrentPrice: current,
		})
	}
	return result, nil
}

func (c *Client) HasPosition(symbol string) (bool, error) {
	positions, err := c.GetPositions(c.accountID)
	if err != nil {
		return false, err
	}
	for _, pos := range positions {
		if strings.EqualFold(pos.Symbol, symbol) && pos.Quantity != 0 {
			return true, nil
		}
	}
	return false, nil
}

func (c *Client) PlaceBracketOrder(req BracketOrderRequest) (*OrderResult, error) {
	if req.Target > 0 {
		logrus.Infof("Placing bracket order for %s: Qty=%d, Entry=%.2f, Stop=%.2f, Target=%.2f",
			req.Symbol, req.Quantity, req.Entry, req.Stop, req.Target)
	} else {
		logrus.Infof("Placing bracket order for %s: Qty=%d, Entry=%.2f, Stop=%.2f (no target)",
			req.Symbol, req.Quantity, req.Entry, req.Stop)
	}

	account, err := c.api.GetAccount(c.accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", c.accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", c.accountID)
	}

	main := &OrderRequest{
		AccountID:      c.accountID,
		OrderType:      LIMIT,
		Symbol:         req.Symbol,
		Quantity:       int64(req.Quantity),
		LimitPrice:     req.Entry,
		TradeAction:    BUY,
		TimeInForceDur: DAY,
	}

	stop := &OrderRequest{
		AccountID:      c.accountID,
		OrderType:      STOP,
		Symbol:         req.Symbol,
		Quantity:       int64(req.Quantity),
		StopPrice:      req.Stop,
		TradeAction:    SELL,
		TimeInForceDur: GOOD_TILL_CANCELLED,
	}

	orders := []*OrderRequest{main, stop}
	
	// Only include target order if a target price is explicitly provided
	if req.Target > 0 {
		target := &OrderRequest{
			AccountID:      c.accountID,
			OrderType:      LIMIT,
			Symbol:         req.Symbol,
			Quantity:       int64(req.Quantity),
			LimitPrice:     req.Target,
			TradeAction:    SELL,
			TimeInForceDur: GOOD_TILL_CANCELLED,
		}
		orders = append(orders, target)
	}

	placed, err := account.PlaceGroupOrder(orders, GroupOrderTypeBRK)
	if err != nil {
		return nil, fmt.Errorf("placing bracket order group: %w", err)
	}
	if len(placed) == 0 {
		return nil, errors.New("trade station returned no orders")
	}

	mainOrder := placed[0]
	result := &OrderResult{
		OrderID: mainOrder.OrderID,
		Status:  string(mainOrder.Status),
		Message: mainOrder.StatusDescription,
	}

	if mainOrder.Status == FILLED {
		result.FilledPrice = mainOrder.FilledPrice
		if len(mainOrder.Legs) > 0 {
			result.FilledQty = int(mainOrder.Legs[0].ExecQuantity)
		}
	}

	return result, nil
}

// PlaceOrder places a single order using TradeStation's OrderRequest structure
// This is a generic method that works for any order type (Market, Limit, Stop, etc.)
func (c *Client) PlaceOrder(order *OrderRequest) (*Order, error) {
	if order == nil {
		return nil, fmt.Errorf("order request cannot be nil")
	}

	account, err := c.api.GetAccount(c.accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", c.accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", c.accountID)
	}

	// Ensure AccountID is set
	if order.AccountID == "" {
		order.AccountID = c.accountID
	}

	logrus.Infof("Placing order: Symbol=%s, Type=%s, Qty=%d, Action=%s", 
		order.Symbol, order.OrderType, order.Quantity, order.TradeAction)

	placed, err := account.PlaceOrder(order)
	if err != nil {
		return nil, fmt.Errorf("placing order: %w", err)
	}

	return placed, nil
}

// PlaceGroupOrder places multiple orders as a normal group using TradeStation's OrderRequest structure
// For OCO or BRK orders, use PlaceOCOOrder or PlaceBracketOrder instead
func (c *Client) PlaceGroupOrder(orders []*OrderRequest) ([]*Order, error) {
	return c.PlaceGroupOrderWithType(orders, GroupOrderTypeNormal)
}

// PlaceGroupOrderWithType places multiple orders as a group with specified type (NORMAL, OCO, or BRK)
func (c *Client) PlaceGroupOrderWithType(orders []*OrderRequest, groupType GroupOrderType) ([]*Order, error) {
	if len(orders) == 0 {
		return nil, fmt.Errorf("orders list cannot be empty")
	}

	account, err := c.api.GetAccount(c.accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", c.accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", c.accountID)
	}

	// Ensure AccountID is set for all orders
	for _, order := range orders {
		if order.AccountID == "" {
			order.AccountID = c.accountID
		}
	}

	logrus.Infof("Placing %s group order with %d orders", groupType, len(orders))

	placed, err := account.PlaceGroupOrder(orders, groupType)
	if err != nil {
		return nil, fmt.Errorf("placing group order: %w", err)
	}

	return placed, nil
}

// PlaceOCOOrder places an OCO (One-Cancels-Other) order group
// When one order fills, the others are automatically cancelled
func (c *Client) PlaceOCOOrder(orders []*OrderRequest) ([]*Order, error) {
	if len(orders) < 2 {
		return nil, fmt.Errorf("OCO orders require at least 2 orders")
	}
	return c.PlaceGroupOrderWithType(orders, GroupOrderTypeOCO)
}

// PlaceBracketOrderGroup places a bracket order group (BRK type)
// Bracket orders are a special OCO for exiting positions - all orders must be same symbol and side
func (c *Client) PlaceBracketOrderGroup(orders []*OrderRequest) ([]*Order, error) {
	if len(orders) < 2 {
		return nil, fmt.Errorf("bracket orders require at least 2 orders")
	}
	return c.PlaceGroupOrderWithType(orders, GroupOrderTypeBRK)
}

// CancelOrder cancels an order by order ID
func (c *Client) CancelOrder(orderID string) error {
	if orderID == "" {
		return fmt.Errorf("order ID cannot be empty")
	}

	account, err := c.api.GetAccount(c.accountID)
	if err != nil {
		return fmt.Errorf("retrieving account %s: %w", c.accountID, err)
	}
	if account == nil {
		return fmt.Errorf("account %s not found", c.accountID)
	}

	logrus.Infof("Canceling order: OrderID=%s", orderID)

	if err := account.CancelOrder(orderID); err != nil {
		return fmt.Errorf("canceling order: %w", err)
	}

	logrus.Infof("Order %s canceled successfully", orderID)
	return nil
}

// GetOpenOrdersForSymbols returns open orders for the given symbols
func (c *Client) GetOpenOrdersForSymbols(symbols []string) (map[string][]*Order, error) {
	account, err := c.api.GetAccount(c.accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", c.accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", c.accountID)
	}

	orders, err := account.GetOrders()
	if err != nil {
		return nil, fmt.Errorf("getting orders: %w", err)
	}

	symbolMap := make(map[string]bool)
	for _, sym := range symbols {
		symbolMap[strings.ToUpper(sym)] = true
	}

	result := make(map[string][]*Order)
	for _, order := range orders {
		// Check if order is open (not filled, canceled, etc.)
		if order.Status != OPEN && order.Status != PARTIAL_FILL_ALIVE && order.Status != RECEIVED {
			continue
		}

		// Check if any leg matches our symbols
		for _, leg := range order.Legs {
			symbol := strings.ToUpper(leg.Symbol)
			if symbolMap[symbol] {
				result[symbol] = append(result[symbol], order)
				break // Only add order once even if multiple legs match
			}
		}
	}

	return result, nil
}

func (c *Client) CalculatePositionSize(entryPrice, stopPrice, riskAmount float64) int {
	if entryPrice <= 0 || stopPrice <= 0 || entryPrice <= stopPrice || riskAmount <= 0 {
		return 0
	}

	riskPerShare := entryPrice - stopPrice
	shares := math.Floor(riskAmount / riskPerShare)

	return int(shares)
}

// GetQuotes fetches current market quotes for the given symbols.
func (c *Client) GetQuotes(symbols []string) ([]*Quote, error) {
	return c.api.GetQuotes(symbols)
}

// Symbol, OptionExpiration, OptionStrike, and OptionSpreadType are defined in markets.go
// GetSymbols retrieves symbol information for the given symbols
func (c *Client) GetSymbols(symbols []string) ([]*Symbol, error) {
	if c.api == nil {
		return nil, fmt.Errorf("tradestation API not initialized")
	}

	tsSymbols, err := c.api.GetSymbols(symbols)
	if err != nil {
		return nil, fmt.Errorf("getting symbols: %w", err)
	}

	result := make([]*Symbol, len(tsSymbols))
	for i, tsSym := range tsSymbols {
		result[i] = &Symbol{
			Symbol:      tsSym.Symbol,
			Description: tsSym.Description,
			Exchange:    tsSym.Exchange,
			Category:    tsSym.Category,
			SubCategory: tsSym.SubCategory,
		}
	}

	return result, nil
}

// GetSymbolsRaw returns raw symbol information in TradeStation format
func (c *Client) GetSymbolsRaw(symbols []string) ([]byte, error) {
	if c.api == nil {
		return nil, fmt.Errorf("tradestation API not initialized")
	}
	return c.api.GetSymbolsRaw(symbols)
}

// GetOptionExpirationsRaw returns the raw TradeStation API response for option expirations
func (c *Client) GetOptionExpirationsRaw(underlying string) ([]byte, error) {
	return c.api.GetOptionExpirationsRaw(underlying)
}

// GetOptionStrikesRaw returns the raw TradeStation API response for option strikes
func (c *Client) GetOptionStrikesRaw(underlying string) ([]byte, error) {
	return c.api.GetOptionStrikesRaw(underlying)
}

// GetOptionSpreadTypesRaw returns the raw TradeStation API response for option spread types
func (c *Client) GetOptionSpreadTypesRaw() ([]byte, error) {
	return c.api.GetOptionSpreadTypesRaw()
}

// GetOptionExpirations retrieves available expiration dates for an underlying symbol
func (c *Client) GetOptionExpirations(underlying string) ([]*OptionExpiration, error) {
	if c.api == nil {
		return nil, fmt.Errorf("tradestation API not initialized")
	}

	tsExpirations, err := c.api.GetOptionExpirations(underlying)
	if err != nil {
		return nil, fmt.Errorf("getting option expirations: %w", err)
	}

	result := make([]*OptionExpiration, len(tsExpirations))
	for i, tsExp := range tsExpirations {
		result[i] = &OptionExpiration{
			ExpirationDate: tsExp.ExpirationDate,
		}
	}

	return result, nil
}

// GetOptionStrikes retrieves available strike prices for an underlying symbol
func (c *Client) GetOptionStrikes(underlying string) ([]*OptionStrike, error) {
	if c.api == nil {
		return nil, fmt.Errorf("tradestation API not initialized")
	}

	tsStrikes, err := c.api.GetOptionStrikes(underlying)
	if err != nil {
		return nil, fmt.Errorf("getting option strikes: %w", err)
	}

	result := make([]*OptionStrike, len(tsStrikes))
	for i, tsStrike := range tsStrikes {
		result[i] = &OptionStrike{
			StrikePrice: tsStrike.StrikePrice,
		}
	}

	return result, nil
}

// GetOptionSpreadTypes retrieves available option spread types
func (c *Client) GetOptionSpreadTypes() ([]*OptionSpreadType, error) {
	if c.api == nil {
		return nil, fmt.Errorf("tradestation API not initialized")
	}

	tsSpreadTypes, err := c.api.GetOptionSpreadTypes()
	if err != nil {
		return nil, fmt.Errorf("getting option spread types: %w", err)
	}

	result := make([]*OptionSpreadType, len(tsSpreadTypes))
	for i, tsST := range tsSpreadTypes {
		result[i] = &OptionSpreadType{
			SpreadType:     tsST.SpreadType,
			Description:    tsST.Description,
			NumLegs:        tsST.NumLegs,
			MaxExpirations: tsST.MaxExpirations,
		}
	}

	return result, nil
}

// ConfirmOrder previews an order without placing it, returning estimated cost and commission
func (c *Client) ConfirmOrder(order *OrderRequest) (*OrderConfirm, error) {
	if order == nil {
		return nil, fmt.Errorf("order request cannot be nil")
	}

	account, err := c.api.GetAccount(c.accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", c.accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", c.accountID)
	}

	// Ensure AccountID is set
	if order.AccountID == "" {
		order.AccountID = c.accountID
	}

	logrus.Infof("Confirming order: Symbol=%s, Type=%s, Qty=%d, Action=%s", 
		order.Symbol, order.OrderType, order.Quantity, order.TradeAction)

	confirm, err := account.ConfirmOrder(order)
	if err != nil {
		return nil, fmt.Errorf("confirming order: %w", err)
	}

	return confirm, nil
}

// ConfirmGroupOrder previews multiple orders without placing them, returning estimated costs
func (c *Client) ConfirmGroupOrder(orders []*OrderRequest) ([]*OrderConfirm, error) {
	if len(orders) == 0 {
		return nil, fmt.Errorf("orders list cannot be empty")
	}

	account, err := c.api.GetAccount(c.accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", c.accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", c.accountID)
	}

	// Ensure AccountID is set for all orders
	for _, order := range orders {
		if order.AccountID == "" {
			order.AccountID = c.accountID
		}
	}

	logrus.Infof("Confirming group order with %d orders", len(orders))

	confirms, err := account.ConfirmGroupOrder(orders, GroupOrderTypeNormal)
	if err != nil {
		return nil, fmt.Errorf("confirming group order: %w", err)
	}

	return confirms, nil
}

// GetHistoricalOrders retrieves historical orders from a specific date.
// Note: For today's date, this uses the /orders endpoint instead of /historicalorders
// because TradeStation's historical orders API doesn't support today's date.
func (c *Client) GetHistoricalOrders(accountID string, since time.Time) ([]*Order, error) {
	account, err := c.api.GetAccount(accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", accountID)
	}

	// Check if the requested date is today
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	sinceDate := time.Date(since.Year(), since.Month(), since.Day(), 0, 0, 0, 0, since.Location())
	
	if sinceDate.Equal(today) || sinceDate.After(today) {
		// For today's date (or future dates), use the regular orders endpoint
		logrus.Infof("Getting orders for account %s (using /orders endpoint for today's date)", accountID)
		
		orders, err := account.GetOrders()
		if err != nil {
			return nil, fmt.Errorf("getting orders: %w", err)
		}
		
		// Filter orders to only include those from today or later
		filtered := make([]*Order, 0)
		for _, order := range orders {
			// Check if order was opened or closed today
			orderDate := order.OpenedDateTime
			if !order.ClosedDateTime.IsZero() {
				orderDate = order.ClosedDateTime
			}
			
			if !orderDate.IsZero() {
				orderDateOnly := time.Date(orderDate.Year(), orderDate.Month(), orderDate.Day(), 0, 0, 0, 0, orderDate.Location())
				if orderDateOnly.Equal(sinceDate) || orderDateOnly.After(sinceDate) {
					filtered = append(filtered, order)
				}
			}
		}
		
		return filtered, nil
	}

	// For past dates, use the historical orders endpoint
	logrus.Infof("Getting historical orders for account %s since %s", accountID, since.Format("2006-01-02"))

	orders, err := account.GetHistoricalOrders(since)
	if err != nil {
		return nil, fmt.Errorf("getting historical orders: %w", err)
	}

	return orders, nil
}

// GetAccount retrieves an Account object for a specific account ID
func (c *Client) GetAccount(accountID string) (*Account, error) {
	return c.api.GetAccount(accountID)
}

// GetBalancesBOD retrieves beginning-of-day balances for an account
func (c *Client) GetBalancesBOD(accountID string) (*Balance, error) {
	account, err := c.api.GetAccount(accountID)
	if err != nil {
		return nil, fmt.Errorf("retrieving account %s: %w", accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf("account %s not found", accountID)
	}

	logrus.Infof("Getting BOD balances for account %s", accountID)

	balance, err := account.GetBalancesBOD()
	if err != nil {
		return nil, fmt.Errorf("getting BOD balances: %w", err)
	}

	return balance, nil
}

// GetAccessToken returns the current access token for API calls
func (c *Client) GetAccessToken() string {
	if c.api == nil {
		return ""
	}
	c.api.CheckAuth()
	token := c.api.Token()
	if token == nil {
		return ""
	}
	return token.AccessToken
}
