# TradeStation Go - Broker Manager Specification

## Overview

TradeStation Go is a low-level broker manager service that handles all TradeStation API interactions. It provides a clean, broker-agnostic interface for order execution, position queries, and market data access.

## Core Principles

1. **No Strategy Logic**: Pure broker interface, no business rules
2. **Symbol-Level Concurrency Control**: Mutex per symbol prevents duplicate orders
3. **Order Deduplication**: Prevents duplicate orders within a time window
4. **Precise Order Management**: Highest priority on accurate order execution
5. **Independent Operation**: Can run multiple instances for different brokers

## Responsibilities

### Authentication & Authorization
- OAuth2 flow with TradeStation
- Token refresh management
- Session state management
- Auth status reporting

### Order Execution
- Single orders (Market, Limit, Stop, Stop-Limit)
- Bracket orders (Entry + Stop + Target)
- OCO orders (One-Cancels-Other)
- Order cancellation
- Order status tracking

### Data Retrieval
- Account information and balances
- Position queries (all positions, single position)
- Order queries (all orders, filtered orders, single order)
- Market data (quotes, bars, streaming)

### Concurrency Control
- Symbol-level mutex for order placement
- Order deduplication (configurable time window, default 5 seconds)
- Order queue per symbol
- Thread-safe operations

## Interface Definition

```go
// BrokerManager is the main interface for broker operations
type BrokerManager interface {
    // Authentication
    Authorize(ctx context.Context, opts AuthOptions) (*AuthStatus, error)
    GetAuthStatus(ctx context.Context) (*AuthStatus, error)
    
    // Account Operations
    GetAccounts(ctx context.Context) ([]Account, error)
    GetAccountBalances(ctx context.Context, accountID string) (*Balance, error)
    
    // Position Operations
    GetPositions(ctx context.Context, accountID string) ([]Position, error)
    GetPosition(ctx context.Context, accountID string, symbol string) (*Position, error)
    
    // Order Operations
    PlaceOrder(ctx context.Context, req OrderRequest) (*Order, error)
    PlaceBracketOrder(ctx context.Context, req BracketOrderRequest) (*OrderGroup, error)
    PlaceOCOOrder(ctx context.Context, req OCOOrderRequest) (*OrderGroup, error)
    CancelOrder(ctx context.Context, orderID string) error
    GetOrders(ctx context.Context, accountID string, filters OrderFilters) ([]Order, error)
    GetOrder(ctx context.Context, orderID string) (*Order, error)
    
    // Market Data
    GetQuote(ctx context.Context, symbol string) (*Quote, error)
    GetQuotes(ctx context.Context, symbols []string) (map[string]*Quote, error)
    SubscribeQuotes(ctx context.Context, symbols []string) (<-chan QuoteUpdate, error)
    SubscribeBars(ctx context.Context, symbol string, interval BarInterval) (<-chan Bar, error)
    
    // Health & Status
    HealthCheck(ctx context.Context) error
    GetConnectionStatus(ctx context.Context) (*ConnectionStatus, error)
}

// OrderRequest - broker-agnostic order structure
type OrderRequest struct {
    AccountID   string
    Symbol      string
    Side        OrderSide    // BUY, SELL, BUYTOCOVER, SELLSHORT
    Quantity    int64
    OrderType   OrderType    // MARKET, LIMIT, STOP, STOP_LIMIT
    LimitPrice  *float64
    StopPrice   *float64
    TimeInForce TimeInForce  // DAY, GTC, IOC, FOK
    // No strategy fields - pure broker request
}

// BracketOrderRequest - entry + stop + target
type BracketOrderRequest struct {
    AccountID   string
    Symbol      string
    Side        OrderSide
    Quantity    int64
    EntryPrice  float64
    StopPrice   float64
    TargetPrice *float64
    TimeInForce TimeInForce
}

// OCOOrderRequest - one-cancels-other
type OCOOrderRequest struct {
    AccountID string
    Symbol    string
    Side      OrderSide
    Quantity  int64
    Orders    []OrderRequest // At least 2 orders
}
```

## Implementation Details

### Concurrency Control

```go
type BrokerManager struct {
    client      *tradestation.Client
    symbolMutex map[string]*sync.Mutex // Per-symbol mutex
    mutexMu     sync.RWMutex           // Protects symbolMutex map
    
    // Order tracking for deduplication
    pendingOrders map[string]time.Time // symbol -> last order time
    pendingMu     sync.RWMutex
    dedupWindow   time.Duration       // Default: 5 seconds
}

func (bm *BrokerManager) PlaceOrder(ctx context.Context, req OrderRequest) (*Order, error) {
    symbol := strings.ToUpper(req.Symbol)
    
    // Get or create mutex for this symbol
    mu := bm.getSymbolMutex(symbol)
    mu.Lock()
    defer mu.Unlock()
    
    // Check for recent duplicate
    if bm.isDuplicate(symbol) {
        return nil, ErrDuplicateOrder
    }
    
    // Mark as pending
    bm.markPending(symbol)
    
    // Place order
    return bm.client.PlaceOrder(convertToTSOrder(req))
}
```

### Order Deduplication

- Track last order time per symbol
- Configurable deduplication window (default: 5 seconds)
- Return error if duplicate detected
- Log duplicate attempts for monitoring

### Error Handling

- Network errors: Retry with exponential backoff
- Auth errors: Return HTTP 401 with authorization URL (see Authentication Error Response below)
- Order errors: Return detailed error with broker message
- Rate limiting: Queue requests or return error

#### Authentication Error Response

When an API request requires authentication but no valid tokens are available, the server returns an HTTP 401 Unauthorized response with the following JSON structure:

```json
{
  "error": "authentication_required",
  "error_description": "Authentication is required to access this resource",
  "auth_url": "https://signin.tradestation.com/authorize?response_type=code&client_id=...&redirect_uri=...&state=...&scope=...&audience=..."
}
```

**Response Fields**:
- `error` (string, required): Always `"authentication_required"` for authentication errors
- `error_description` (string, required): Human-readable description
- `auth_url` (string, required): OAuth2 authorization URL that clients should redirect users to

**Client Behavior**:
1. Client receives 401 response with `auth_url`
2. Client redirects user to `auth_url` for authentication
3. User completes OAuth2 flow via callback endpoint
4. Client retries original request (should now succeed)

**Protected Endpoints**: All endpoints that call TradeStation API return this error format when authentication is required.

**Non-Protected Endpoints**: `/health`, `/status`, `/auth/status`, `/auth`, and `/auth/callback` never return this error format.

## REST API Endpoints

If run as a separate service, expose these endpoints:

### Health & Status
- `GET /health` - Health check
- `GET /status` - Connection and auth status

### Authentication
- `GET /auth/status` - Get current auth status
- `POST /auth/authorize` - Trigger authorization flow
- `POST /auth/refresh` - Manually refresh token

### Accounts
- `GET /accounts` - List all accounts
- `GET /accounts/{id}` - Get account details
- `GET /accounts/{id}/balances` - Get account balances

### Positions
- `GET /accounts/{id}/positions` - List all positions
- `GET /accounts/{id}/positions/{symbol}` - Get specific position

### Orders
- `GET /accounts/{id}/orders` - List orders (with filters)
- `GET /orders/{id}` - Get order details
- `POST /orders` - Place single order
- `POST /orders/bracket` - Place bracket order
- `POST /orders/oco` - Place OCO order
- `DELETE /orders/{id}` - Cancel order

### Market Data
- `GET /quotes/{symbol}` - Get current quote
- `POST /quotes/batch` - Get multiple quotes
- `WS /quotes/stream` - WebSocket stream for quotes
- `WS /bars/stream` - WebSocket stream for bars

## Configuration

```go
type Config struct {
    // TradeStation API
    APIKey    string
    Secret    string
    AccountID string
    Environment string // "SIM" or "LIVE"
    
    // Concurrency
    DedupWindow time.Duration // Default: 5 seconds
    
    // Connection
    Timeout     time.Duration
    RetryCount  int
    RetryDelay  time.Duration
    
    // Logging
    LogLevel    string
}
```

## Testing Requirements

### Unit Tests
- Mutex behavior (concurrent orders for same symbol)
- Order deduplication logic
- Error handling
- Auth flow

### Integration Tests
- Real TradeStation SIM API calls
- Order placement and cancellation
- Position queries
- Market data streaming

### Load Tests
- Concurrent order placement (same symbol)
- Concurrent order placement (different symbols)
- High-frequency quote requests

## Monitoring

### Metrics
- Order placement success rate
- Order placement latency
- Duplicate order attempts
- Auth token refresh frequency
- API error rate by type

### Logging
- All order placements (with correlation ID)
- Auth events
- Errors with full context
- Duplicate order attempts

### Alerts
- Auth failures
- High error rate
- Duplicate order detection
- Service unavailability

## Server Component

The `server/` component provides HTTP endpoints and information screens for monitoring the broker manager.

### Information Screens

1. **Account Overview**
   - Account ID, alias, type
   - Balance, buying power, account value
   - Auth status

2. **Positions Table**
   - Symbol, quantity, average price
   - Current price, market value
   - Unrealized P&L

3. **Orders Table**
   - Order ID, symbol, type, side
   - Quantity, price, status
   - Opened at, filled at
   - Filters and search

4. **Connection Status**
   - Auth status indicator
   - Last API call time
   - Error count

### Server Responsibilities
- Expose REST API endpoints (see REST API Endpoints section)
- Serve dashboard/information screens
- WebSocket endpoints for real-time updates
- Health check endpoints

## Dependencies

- `github.com/penny-vault/tradestation` - TradeStation API client
- `github.com/sirupsen/logrus` - Logging
- `github.com/spf13/viper` - Configuration

## Project Structure

```
tradestation-go/
├── library/          # TradeStation API library (single solid library)
│   ├── client.go     # Core client
│   ├── auth.go       # Authentication
│   ├── orders.go     # Order execution
│   ├── account_info.go
│   ├── quotes.go
│   ├── barstream.go
│   └── ...           # All TradeStation API code
│
├── server/           # Server with information screens
│   ├── handlers.go   # HTTP handlers
│   ├── dashboard.go   # Dashboard UI
│   └── ...           # Server and UI code
│
├── cmd/              # Executables
│   └── broker-manager/
│
├── docs/             # Documentation
└── test/             # Tests
```

## Migration from Current Codebase

### Files to Copy/Adapt
- All TradeStation API code → `library/`
- Server/UI code → `server/`

### Changes Required
1. Consolidate internal/external into single `library/` package
2. Add symbol-level mutex map
3. Add order deduplication logic
4. Remove strategy-specific code
5. Add REST API layer in `server/`
6. Add comprehensive error handling
7. Add health checks
8. Add dashboard/information screens in `server/`

## Future Enhancements

1. Support for multiple TradeStation accounts
2. Order modification (if TradeStation supports)
3. Advanced order types
4. WebSocket reconnection with exponential backoff
5. Order execution analytics

