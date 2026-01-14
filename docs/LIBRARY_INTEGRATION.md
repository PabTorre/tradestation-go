# Library Integration Guide

## Overview

The TradeStation Go library (`tradestation-go`) provides a comprehensive Go client for interacting with the TradeStation API. This library enables you to integrate TradeStation trading capabilities directly into your Go applications.

### What This Library Provides

- **Authentication**: OAuth2 authentication with TradeStation
- **Order Management**: Place single orders, bracket orders, and OCO (One-Cancels-Other) orders
- **Account Information**: Retrieve account balances, positions, and order history
- **Market Data**: Real-time quotes and historical bar data
- **Concurrency Control**: Symbol-level mutex for safe concurrent order placement
- **Order Deduplication**: Prevents duplicate orders within a configurable time window

### When to Use Library Integration vs REST API

**Use the Library Integration** when:
- You're building a Go application
- You need direct programmatic control over TradeStation operations
- You want to integrate trading logic directly into your application
- You need type-safe interfaces and compile-time error checking
- You want to leverage Go's concurrency features

**Use the REST API** (see [REST API Integration Guide](./REST_API_INTEGRATION.md)) when:
- You're building a non-Go application
- You need language-agnostic integration
- You want to interact with the service via HTTP
- You're building microservices or distributed systems
- You need to integrate from multiple programming languages

## Prerequisites

Before integrating the TradeStation Go library, ensure you have:

### Go Version Requirements

- **Go 1.20 or later** (see `library/go.mod` for exact version requirements)
- Go modules enabled (default in Go 1.16+)

### TradeStation API Credentials

You need the following credentials from TradeStation:

1. **API Key** (Client ID) - Your TradeStation application's OAuth2 client ID
2. **Secret** (Client Secret) - Your TradeStation application's OAuth2 client secret
3. **Account ID** - Your TradeStation account identifier

To obtain these credentials:
- Log in to your TradeStation account
- Navigate to the API/Developer section
- Create a new application or use an existing one
- Copy the API Key, Secret, and your Account ID

### Required Environment Variables

The library requires the following environment variables:

- `TRADESTATION_API_KEY` - Your TradeStation API key (required)
- `TRADESTATION_SECRET` - Your TradeStation API secret (required)
- `TRADESTATION_ACCOUNT_ID` - Your TradeStation account ID (required)
- `TRADING_ENVIRONMENT` - Trading environment: `SIM` (simulation) or `LIVE` (production). Defaults to `SIM` if not set.

### Account Setup

Ensure your TradeStation account is properly configured:
- Account is active and in good standing
- API access is enabled for your account
- Appropriate permissions are granted for trading operations

## Quick Start

This section provides a minimal working example to get you started quickly.

### Minimal Example

Here's a complete example that initializes the client, authenticates, and retrieves account information:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "tradestation-go"
)

func main() {
    // Set environment variables (in production, set these in your environment)
    os.Setenv("TRADESTATION_API_KEY", "your-api-key")
    os.Setenv("TRADESTATION_SECRET", "your-secret")
    os.Setenv("TRADESTATION_ACCOUNT_ID", "your-account-id")
    os.Setenv("TRADING_ENVIRONMENT", "SIM")

    // Create client
    client, err := tradestation.NewClient()
    if err != nil {
        log.Fatal("Failed to create client:", err)
    }

    // Authenticate
    ctx := context.Background()
    authStatus, err := client.Authorize(ctx, tradestation.AuthOptions{})
    if err != nil {
        log.Fatal("Failed to authorize:", err)
    }

    // Check if authentication requires user interaction
    if authStatus.RequiresInteraction {
        fmt.Printf("Please visit this URL to authorize: %s\n", authStatus.AuthorizationURL)
        // In a real application, you would handle the OAuth callback
        // See the Authentication section for details
        return
    }

    // Get account information
    accounts, err := client.GetAccounts()
    if err != nil {
        log.Fatal("Failed to get accounts:", err)
    }

    // Print account balances
    for _, account := range accounts {
        fmt.Printf("Account: %s\n", account.AccountID)
        fmt.Printf("  Type: %s\n", account.AccountType)
        fmt.Printf("  Cash Balance: $%.2f\n", account.CashBalance)
        fmt.Printf("  Buying Power: $%.2f\n", account.BuyingPower)
        fmt.Printf("  Account Value: $%.2f\n\n", account.AccountValue)
    }
}
```

### Running the Example

1. Save the code to a file (e.g., `main.go`)
2. Initialize a Go module: `go mod init your-project`
3. Install the library: `go get tradestation-go`
4. Set environment variables (or modify the code to set them)
5. Run: `go run main.go`

## Installation

### Go Module Setup

If you're starting a new project:

```bash
go mod init your-project-name
```

### Install the Library

Install the TradeStation Go library using `go get`:

```bash
go get tradestation-go
```

This will add the library to your `go.mod` file and download it to your module cache.

### Package Import

Import the library in your Go code:

```go
import "tradestation-go"
```

Or with an alias:

```go
import ts "tradestation-go"
```

### Dependency Management

The library uses Go modules for dependency management. After installation, the library and its dependencies will be listed in your `go.mod` file. To update to the latest version:

```bash
go get -u tradestation-go
go mod tidy
```

## Configuration

The library uses environment variables for configuration. All configuration is loaded when you create a new client using `tradestation.NewClient()`.

### Environment Variables

The following environment variables are required or optional:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `TRADESTATION_API_KEY` | Yes | - | Your TradeStation API key (OAuth2 Client ID) |
| `TRADESTATION_SECRET` | Yes | - | Your TradeStation API secret (OAuth2 Client Secret) |
| `TRADESTATION_ACCOUNT_ID` | Yes | - | Your TradeStation account identifier |
| `TRADING_ENVIRONMENT` | No | `SIM` | Trading environment: `SIM` or `LIVE` |

### Setting Environment Variables

#### Linux/macOS

```bash
export TRADESTATION_API_KEY="your-api-key"
export TRADESTATION_SECRET="your-secret"
export TRADESTATION_ACCOUNT_ID="your-account-id"
export TRADING_ENVIRONMENT="SIM"
```

#### Windows (Command Prompt)

```cmd
set TRADESTATION_API_KEY=your-api-key
set TRADESTATION_SECRET=your-secret
set TRADESTATION_ACCOUNT_ID=your-account-id
set TRADING_ENVIRONMENT=SIM
```

#### Windows (PowerShell)

```powershell
$env:TRADESTATION_API_KEY="your-api-key"
$env:TRADESTATION_SECRET="your-secret"
$env:TRADESTATION_ACCOUNT_ID="your-account-id"
$env:TRADING_ENVIRONMENT="SIM"
```

#### Using a .env File

You can use a `.env` file with a library like `godotenv`:

```go
import (
    "github.com/joho/godotenv"
    "tradestation-go"
)

func init() {
    godotenv.Load() // Load .env file
}
```

### Trading Environment: SIM vs LIVE

**SIM (Simulation Mode)** - Default:
- Uses TradeStation's simulation environment
- No real money is at risk
- Ideal for development and testing
- Same API structure as LIVE mode
- Set `TRADING_ENVIRONMENT=SIM`

**LIVE (Production Mode)**:
- Uses your actual TradeStation account
- Real money is at risk
- Only use after thorough testing in SIM mode
- Set `TRADING_ENVIRONMENT=LIVE`

⚠️ **Warning**: When `TRADING_ENVIRONMENT` is set to `LIVE`, the library will display a warning message. Always test thoroughly in SIM mode before using LIVE mode.

### Configuration Validation

The library validates configuration when you create a client:

```go
client, err := tradestation.NewClient()
if err != nil {
    // Configuration error - missing environment variables or invalid values
    log.Fatal(err)
}
```

Common configuration errors:
- Missing required environment variables
- Invalid `TRADING_ENVIRONMENT` value (must be `SIM` or `LIVE`)
- Empty or malformed credentials

## Authentication

The TradeStation Go library uses OAuth2 for authentication. The library handles the OAuth2 flow, token management, and token refresh automatically.

### OAuth2 Flow Overview

1. **Initial Authorization**: User authorizes the application via TradeStation's authorization URL
2. **Token Exchange**: The library exchanges the authorization code for access and refresh tokens
3. **Token Usage**: Access tokens are used for API requests
4. **Token Refresh**: The library automatically refreshes expired access tokens using the refresh token

### Client Initialization

Create a client instance:

```go
client, err := tradestation.NewClient()
if err != nil {
    log.Fatal("Failed to create client:", err)
}
```

The client reads configuration from environment variables (see Configuration section).

### Authentication Methods

#### Method 1: Automatic Authentication (with Browser)

The simplest approach uses the browser for OAuth2 authorization:

```go
ctx := context.Background()
authStatus, err := client.Authorize(ctx, tradestation.AuthOptions{})
if err != nil {
    log.Fatal("Authentication failed:", err)
}

if authStatus.RequiresInteraction {
    // User needs to authorize - the library will open a browser automatically
    // Or you can manually visit authStatus.AuthorizationURL
    fmt.Printf("Please authorize at: %s\n", authStatus.AuthorizationURL)
}
```

#### Method 2: Manual Authentication (No Browser)

For headless environments or when you want manual control:

```go
ctx := context.Background()
authStatus, err := client.Authorize(ctx, tradestation.AuthOptions{
    NoBrowser: true, // Don't open browser automatically
})
if err != nil {
    log.Fatal("Authentication failed:", err)
}

if authStatus.RequiresInteraction {
    // Display URL for user to visit manually
    fmt.Printf("Please visit this URL to authorize:\n%s\n", authStatus.AuthorizationURL)
    
    // Handle OAuth callback (see OAuth Callback Handling below)
    // After callback, authentication is complete
}
```

#### Method 3: Force Re-authentication

To force re-authentication (e.g., when switching accounts):

```go
authStatus, err := client.Authorize(ctx, tradestation.AuthOptions{
    Force: true, // Force re-authentication
})
```

### OAuth Callback Handling

After the user authorizes your application, TradeStation redirects to a callback URL. The library handles this automatically when using the default callback port. For custom implementations, you need to handle the callback:

```go
// After user authorizes, TradeStation redirects with a code parameter
// Extract the code and state from the callback URL
code := "authorization-code-from-callback"
state := "state-value-from-callback"

// Complete the authorization
_, err := client.HandleOAuthCallback(code, state)
if err != nil {
    log.Fatal("Failed to complete authorization:", err)
}
```

### Token Management

The library automatically manages tokens:
- **Token Storage**: Tokens are stored securely (encrypted) in a state file
- **Token Refresh**: Access tokens are automatically refreshed before expiration
- **Token Validation**: The library checks token validity before API requests

### Checking Authentication Status

Check the current authentication status without initiating authentication:

```go
status := client.CurrentAuthStatus()

if status.AccessTokenValid {
    fmt.Printf("Authenticated - Token expires in %d seconds\n", 
        status.AccessTokenSecondsRemaining)
} else if status.RequiresInteraction {
    fmt.Printf("Authentication required: %s\n", status.AuthorizationURL)
}
```

### Token Refresh

The library automatically refreshes tokens when needed. Manual refresh is typically not required, but you can ensure tokens are fresh:

```go
client.CheckAuth() // Checks and refreshes tokens if needed
```

### Authentication Options

The `AuthOptions` struct provides control over authentication behavior:

```go
type AuthOptions struct {
    Force        bool   // Force re-authentication
    NoBrowser    bool   // Don't open browser automatically
    CallbackPort string // Custom callback port (default: 8400)
}
```

### Common Authentication Scenarios

#### First-Time Authentication

```go
ctx := context.Background()
authStatus, err := client.Authorize(ctx, tradestation.AuthOptions{})
if err != nil {
    log.Fatal(err)
}

if authStatus.RequiresInteraction {
    // User needs to authorize
    fmt.Printf("Visit: %s\n", authStatus.AuthorizationURL)
    // Handle callback...
}
```

#### Checking Existing Authentication

```go
status := client.CurrentAuthStatus()
if !status.AccessTokenValid {
    // Re-authenticate if needed
    _, err := client.Authorize(ctx, tradestation.AuthOptions{})
    // ...
}
```

#### Headless Server Authentication

For servers without browser access:

```go
authStatus, err := client.Authorize(ctx, tradestation.AuthOptions{
    NoBrowser: true,
})
// Provide authStatus.AuthorizationURL to user/admin
// After authorization, handle callback programmatically
```

### Authentication Errors

Common authentication errors:

- **Missing credentials**: Ensure `TRADESTATION_API_KEY` and `TRADESTATION_SECRET` are set
- **Invalid credentials**: Verify your API key and secret are correct
- **Token expiration**: The library handles this automatically via refresh tokens
- **Authorization required**: User needs to complete OAuth2 flow (see `RequiresInteraction` in `AuthStatus`)

See the [Error Handling](#error-handling) section for more details on handling authentication errors.

## Package Structure

The TradeStation Go library is organized as a single package: `tradestation-go`. All functionality is accessible through the `Client` struct, which provides methods for authentication, account management, order placement, position queries, and market data access.

### Main Types

The library provides several key types:

- **`Client`**: The main client struct for interacting with the TradeStation API
- **`AccountInfo`**: Simplified account information (AccountID, AccountType, BuyingPower, CashBalance, AccountValue)
- **`PositionInfo`**: Simplified position information (Symbol, Quantity, AveragePrice, CurrentPrice)
- **`OrderResult`**: Result of order placement (OrderID, Status, FilledPrice, FilledQty, Message)
- **`AuthStatus`**: Current authentication status (token expiration, refresh token presence, etc.)
- **`OrderRequest`**: Request structure for placing orders (Symbol, Quantity, OrderType, TradeAction, etc.)
- **`BracketOrderRequest`**: Simplified request for bracket orders (Symbol, Quantity, Entry, Stop, Target)
- **`OrderConfirm`**: Order confirmation/preview (EstimatedCost, EstimatedCommission, etc.)
- **`Quote`**: Market quote data (Bid, Ask, Last, High, Low, etc.)
- **`Bar`**: Historical bar data (Open, High, Low, Close, Volume, etc.)

### Client Structure

The `Client` struct encapsulates:
- API client for HTTP requests
- Configuration (API keys, account ID, environment)
- Current account ID
- Last authentication status

All operations are performed through methods on the `Client` instance.

## Core Operations

### Account Operations

The library provides several methods for retrieving account information:

#### Get Accounts

`GetAccounts()` retrieves all accounts associated with your credentials, along with their balances:

```go
accounts, err := client.GetAccounts()
if err != nil {
    log.Fatal(err)
}

for _, account := range accounts {
    fmt.Printf("Account: %s (%s)\n", account.AccountID, account.AccountType)
    fmt.Printf("  Cash Balance: $%.2f\n", account.CashBalance)
    fmt.Printf("  Buying Power: $%.2f\n", account.BuyingPower)
    fmt.Printf("  Account Value: $%.2f\n", account.AccountValue)
}
```

#### Get Specific Account

`GetAccount(accountID string)` retrieves an `Account` object for a specific account ID, which provides access to lower-level account methods:

```go
account, err := client.GetAccount("YOUR_ACCOUNT_ID")
if err != nil {
    log.Fatal(err)
}

// Get current balances
balance, err := account.GetBalances()
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Equity: $%.2f\n", balance.Equity)
fmt.Printf("Buying Power: $%.2f\n", balance.BuyingPower)
```

#### Get Beginning-of-Day Balances

`GetBalancesBOD(accountID string)` retrieves beginning-of-day balances for an account:

```go
balance, err := client.GetBalancesBOD("YOUR_ACCOUNT_ID")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("BOD Cash Balance: $%.2f\n", balance.CashBalance)
```

### Position Queries

#### Get All Positions

`GetPositions(accountID string)` retrieves all open positions for an account:

```go
positions, err := client.GetPositions("YOUR_ACCOUNT_ID")
if err != nil {
    log.Fatal(err)
}

for _, pos := range positions {
    fmt.Printf("Symbol: %s\n", pos.Symbol)
    fmt.Printf("  Quantity: %d\n", pos.Quantity)
    fmt.Printf("  Average Price: $%.2f\n", pos.AveragePrice)
    fmt.Printf("  Current Price: $%.2f\n", pos.CurrentPrice)
}
```

#### Check for Position

`HasPosition(symbol string)` checks if a position exists for a specific symbol:

```go
hasPos, err := client.HasPosition("AAPL")
if err != nil {
    log.Fatal(err)
}

if hasPos {
    fmt.Println("AAPL position exists")
}
```

**Note**: `HasPosition()` uses the account ID configured on the client. Make sure to set the account ID when creating the client or use `GetPositions()` and filter manually for more control.

### Order Placement

#### Place Single Order

`PlaceOrder(order *OrderRequest)` places a single order. The `OrderRequest` struct allows you to specify order type, quantity, action, and pricing:

```go
order := &OrderRequest{
    AccountID:  "YOUR_ACCOUNT_ID",
    Symbol:     "AAPL",
    Quantity:   100,
    OrderType:  "Limit",  // or "Market", "Stop", "StopLimit"
    TradeAction: "BUY",    // or "SELL", "BUYTOCOVER", "SELLSHORT"
    LimitPrice: 150.00,
    TimeInForce: TimeInForce{
        Duration: DAY,
    },
}

placedOrder, err := client.PlaceOrder(order)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Order placed: %s\n", placedOrder.OrderID)
fmt.Printf("Status: %s\n", placedOrder.Status)
```

#### Place Bracket Order

`PlaceBracketOrder(req BracketOrderRequest)` places a bracket order (entry order with stop-loss and optional take-profit):

```go
bracket := BracketOrderRequest{
    Symbol:   "AAPL",
    Quantity: 100,
    Entry:    150.00,
    Stop:     145.00,
    Target:   160.00,  // Optional: set to 0 to omit target
}

result, err := client.PlaceBracketOrder(bracket)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Bracket order placed: %s\n", result.OrderID)
```

#### Place OCO Order

`PlaceOCOOrder(orders []*OrderRequest)` places an OCO (One-Cancels-Other) order group. When one order fills, the others are automatically cancelled:

```go
order1 := &OrderRequest{
    Symbol:     "AAPL",
    Quantity:   100,
    OrderType:  "Limit",
    TradeAction: "BUY",
    LimitPrice: 150.00,
    TimeInForce: TimeInForce{Duration: DAY},
}

order2 := &OrderRequest{
    Symbol:     "AAPL",
    Quantity:   100,
    OrderType:  "Limit",
    TradeAction: "BUY",
    LimitPrice: 151.00,
    TimeInForce: TimeInForce{Duration: DAY},
}

orders, err := client.PlaceOCOOrder([]*OrderRequest{order1, order2})
if err != nil {
    log.Fatal(err)
}

fmt.Printf("OCO order placed with %d orders\n", len(orders))
```

#### Confirm Order (Preview)

`ConfirmOrder(order *OrderRequest)` previews an order without placing it, returning estimated cost and commission:

```go
order := &OrderRequest{
    AccountID:  "YOUR_ACCOUNT_ID",
    Symbol:     "AAPL",
    Quantity:   100,
    OrderType:  "Market",
    TradeAction: "BUY",
}

confirm, err := client.ConfirmOrder(order)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Estimated Cost: $%s\n", confirm.EstimatedCost)
fmt.Printf("Estimated Commission: $%s\n", confirm.EstimatedCommission)
```

#### Cancel Order

`CancelOrder(orderID string)` cancels an order by order ID:

```go
err := client.CancelOrder("ORDER_ID")
if err != nil {
    log.Fatal(err)
}

fmt.Println("Order cancelled successfully")
```

#### Get Open Orders

`GetOpenOrdersForSymbols(symbols []string)` retrieves open orders for specific symbols:

```go
orders, err := client.GetOpenOrdersForSymbols([]string{"AAPL", "MSFT"})
if err != nil {
    log.Fatal(err)
}

for symbol, orderList := range orders {
    fmt.Printf("Symbol: %s - %d open orders\n", symbol, len(orderList))
    for _, order := range orderList {
        fmt.Printf("  Order ID: %s, Status: %s\n", order.OrderID, order.Status)
    }
}
```

#### Get Historical Orders

`GetHistoricalOrders(accountID string, since time.Time)` retrieves historical orders from a specific date:

```go
since := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
orders, err := client.GetHistoricalOrders("YOUR_ACCOUNT_ID", since)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Retrieved %d historical orders\n", len(orders))
```

**Note**: For today's date, this method automatically uses the `/orders` endpoint instead of `/historicalorders` because TradeStation's historical orders API doesn't support today's date.

#### Calculate Position Size

`CalculatePositionSize(entryPrice, stopPrice, riskAmount float64) int` calculates the position size based on risk amount:

```go
entryPrice := 150.00
stopPrice := 145.00
riskAmount := 500.00  // Risk $500

shares := client.CalculatePositionSize(entryPrice, stopPrice, riskAmount)
fmt.Printf("Position size: %d shares\n", shares)
```

### Market Data

#### Get Quotes

`GetQuotes(symbols []string)` retrieves current market quotes for symbols:

```go
quotes, err := client.GetQuotes([]string{"AAPL", "MSFT", "GOOGL"})
if err != nil {
    log.Fatal(err)
}

for _, quote := range quotes {
    fmt.Printf("Symbol: %s\n", quote.Symbol)
    fmt.Printf("  Bid: $%.2f (Size: %d)\n", quote.Bid, quote.BidSize)
    fmt.Printf("  Ask: $%.2f (Size: %d)\n", quote.Ask, quote.AskSize)
    fmt.Printf("  Last: $%.2f\n", quote.Last)
    fmt.Printf("  Volume: %d\n", quote.Volume)
}
```

#### Get Historical Bars

`GetHistoricalBars(symbol, interval, unit, barsBack, startDate, endDate)` retrieves historical bar data:

```go
// Get 100 daily bars
bars, err := client.GetHistoricalBars(
    "AAPL",
    "",              // interval (empty for daily)
    UNIT_DAILY,      // unit
    &[]int{100}[0],  // barsBack
    nil,             // startDate
    nil,             // endDate
)
if err != nil {
    log.Fatal(err)
}

for _, bar := range bars {
    fmt.Printf("Date: %s, O: %.2f, H: %.2f, L: %.2f, C: %.2f, V: %d\n",
        bar.Time, bar.Open, bar.High, bar.Low, bar.Close, bar.Volume)
}
```

#### Get Daily Bars (Convenience Method)

`GetDailyBars(symbol string, barsBack int, startDate *time.Time)` is a convenience method for daily bars:

```go
bars, err := client.GetDailyBars("AAPL", 100, nil)
if err != nil {
    log.Fatal(err)
}
```

#### Get Intraday Bars (Convenience Method)

`GetIntradayBars(symbol string, interval BarInterval, barsBack int)` is a convenience method for intraday bars:

```go
bars, err := client.GetIntradayBars("AAPL", "5", 100)  // 5-minute bars
if err != nil {
    log.Fatal(err)
}
```

## Error Handling

The library uses Go's standard error handling patterns. All methods return errors that should be checked and handled appropriately.

### Authentication Errors

The `AuthenticationRequiredError` type is returned when authentication is required:

```go
import "tradestation-go"

accounts, err := client.GetAccounts()
if err != nil {
    var authErr *tradestation.AuthenticationRequiredError
    if errors.As(err, &authErr) {
        // Authentication required
        fmt.Printf("Authorization URL: %s\n", authErr.AuthorizationURL)
        // Redirect user to authErr.AuthorizationURL
    } else {
        log.Fatal(err)
    }
}
```

### Network Errors

Network errors can occur due to connectivity issues, timeouts, or API unavailability:

```go
quotes, err := client.GetQuotes([]string{"AAPL"})
if err != nil {
    // Check for network errors
    if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "connection") {
        // Retry logic or handle network error
        log.Printf("Network error: %v", err)
    } else {
        log.Fatal(err)
    }
}
```

### API Errors

The TradeStation API may return errors for invalid requests, insufficient funds, invalid symbols, etc.:

```go
order, err := client.PlaceOrder(orderRequest)
if err != nil {
    // API errors are returned as standard Go errors with descriptive messages
    log.Printf("Order placement failed: %v", err)
    // Check error message for specific error types
    if strings.Contains(err.Error(), "insufficient") {
        // Handle insufficient funds
    } else if strings.Contains(err.Error(), "invalid symbol") {
        // Handle invalid symbol
    }
}
```

### Context Cancellation

For operations that support context (some methods accept `context.Context`), handle context cancellation:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

accounts, err := client.Accounts(ctx)
if err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        log.Println("Request timed out")
    } else if errors.Is(err, context.Canceled) {
        log.Println("Request was cancelled")
    } else {
        log.Fatal(err)
    }
}
```

### Best Practices

1. **Always check errors**: Never ignore errors returned by library methods
2. **Handle authentication errors**: Check for `AuthenticationRequiredError` and handle appropriately
3. **Implement retry logic**: For transient network errors, implement exponential backoff retry logic
4. **Use context for timeouts**: Use `context.Context` for operations that support it to set timeouts and enable cancellation
5. **Log errors appropriately**: Log errors with sufficient context for debugging

## Advanced Topics

### Concurrency Control

The TradeStation Go library is designed to be thread-safe. However, when placing orders concurrently, consider the following:

#### Symbol-Level Mutex (Library-Level)

The library internally uses symbol-level mutexes for order placement to prevent race conditions. This means:
- Multiple orders for different symbols can be placed concurrently
- Orders for the same symbol are serialized to prevent duplicates
- This is handled automatically by the library

#### Order Deduplication

The library includes order deduplication features to prevent duplicate orders within a configurable time window (default: 5 seconds). This helps prevent:
- Accidental duplicate orders from retry logic
- Race conditions when multiple processes attempt to place the same order
- Unintended position sizes

These features are internal to the library and work automatically. For external deduplication, you may want to implement your own logic using order IDs or request hashes.

### Best Practices

1. **Reuse Client Instances**: Create a single `Client` instance and reuse it for multiple operations rather than creating new clients for each request
2. **Monitor Authentication Status**: Periodically check `CurrentAuthStatus()` to ensure tokens are valid
3. **Handle Token Refresh**: The library handles token refresh automatically, but monitor for authentication errors
4. **Use Appropriate Order Types**: Use market orders for immediate execution, limit orders for price control, and bracket orders for risk management
5. **Validate Orders Before Placement**: Use `ConfirmOrder()` to preview orders and validate costs before placing them
6. **Implement Error Recovery**: Implement retry logic with exponential backoff for transient errors
7. **Rate Limiting**: Be aware of TradeStation API rate limits and implement appropriate throttling if needed

### Performance Considerations

1. **Connection Pooling**: The library uses HTTP connection pooling internally for efficient request handling
2. **Concurrent Requests**: Different symbols can be queried concurrently for better performance
3. **Batch Operations**: When possible, batch multiple symbol queries into a single request (e.g., `GetQuotes([]string{"AAPL", "MSFT", "GOOGL"})`)
4. **Caching**: Consider caching account information and positions if you need frequent access
5. **Context Timeouts**: Use context timeouts to prevent long-running requests from blocking your application

## Troubleshooting

### Common Issues

#### "Authentication is required" Error

**Symptom**: Receiving `AuthenticationRequiredError` when making API calls.

**Solutions**:
1. Verify that `TRADESTATION_API_KEY` and `TRADESTATION_SECRET` are set correctly
2. Check that the OAuth2 flow has been completed (check for refresh token)
3. Ensure tokens haven't expired (refresh tokens typically last longer than access tokens)
4. Re-run the authentication flow if tokens are invalid

#### "Account not found" Error

**Symptom**: `GetAccount()` or account-specific operations fail with "account not found".

**Solutions**:
1. Verify that `TRADESTATION_ACCOUNT_ID` is set correctly
2. Use `GetAccounts()` to list all available accounts and verify the account ID
3. Ensure the account ID matches the account associated with your API credentials

#### "Invalid symbol" Error

**Symptom**: Order placement or market data queries fail with "invalid symbol".

**Solutions**:
1. Verify the symbol format (e.g., "AAPL" not "aapl" or "AAPL.US")
2. Check that the symbol is valid and tradeable
3. For options, ensure the option symbol format is correct

#### Network Timeouts

**Symptom**: Requests time out or fail with connection errors.

**Solutions**:
1. Check network connectivity
2. Verify that TradeStation API endpoints are accessible
3. Implement retry logic with exponential backoff
4. Check if you're hitting rate limits (reduce request frequency)
5. Use context with timeouts for better control

#### Token Refresh Failures

**Symptom**: Authentication works initially but fails after tokens expire.

**Solutions**:
1. Ensure `offline_access` scope is requested during OAuth2 flow (enables refresh tokens)
2. Check that refresh tokens are being stored correctly
3. Verify that the refresh token hasn't expired (refresh tokens have longer expiration)
4. Re-authenticate if refresh tokens are invalid

### Debugging Tips

1. **Enable Debug Logging**: Set `TRADESTATION_DEBUG=true` to enable detailed logging
2. **Check Authentication Status**: Use `CurrentAuthStatus()` to inspect token state
3. **Verify Configuration**: Print configuration values (excluding secrets) to verify environment variables
4. **Test with SIM Environment**: Use `TRADING_ENVIRONMENT=SIM` for testing without affecting real accounts
5. **Review Error Messages**: Error messages from the library often contain detailed information about the failure
6. **Check TradeStation API Status**: Verify that TradeStation API is operational

### Getting Help

1. **Documentation**: Review the [REST API Integration Guide](./REST_API_INTEGRATION.md) for API details
2. **OpenAPI Specification**: Check `server/openapi.yaml` for detailed API schemas
3. **Library README**: See `library/README.md` for library-specific information
4. **Code Examples**: Review the `library/cmd/` directory for example implementations
5. **Issue Reporting**: If you encounter bugs, report them with:
   - Error messages and stack traces
   - Configuration (excluding secrets)
   - Steps to reproduce
   - Go version and library version

## Security Best Practices

### Credential Storage

1. **Never Hardcode Credentials**: Always use environment variables or secure configuration management
2. **Use Environment Variables**: Store `TRADESTATION_API_KEY`, `TRADESTATION_SECRET`, and `TRADESTATION_ACCOUNT_ID` in environment variables
3. **Secure Configuration Files**: If using configuration files, ensure proper file permissions (readable only by the application user)
4. **Avoid Version Control**: Never commit credentials to version control. Use `.gitignore` to exclude configuration files
5. **Use Secret Management**: For production deployments, use secret management systems (e.g., HashiCorp Vault, AWS Secrets Manager, Kubernetes Secrets)

### Token Management

1. **Secure Token Storage**: Access tokens and refresh tokens should be stored securely (encrypted at rest if possible)
2. **Token Rotation**: The library handles token refresh automatically, but monitor for token expiration
3. **Token Expiration**: Access tokens expire quickly (typically within an hour); refresh tokens last longer
4. **Refresh Token Security**: Refresh tokens provide long-term access; protect them as carefully as API secrets
5. **Token Cleanup**: Clear tokens when no longer needed or when authentication is reset

### Secure Connections

1. **HTTPS Only**: The library uses HTTPS for all API communications
2. **Certificate Validation**: Ensure your system validates SSL certificates (default in Go)
3. **Network Security**: Run the application in a secure network environment

### Environment Separation

1. **SIM vs LIVE**: Always use `TRADING_ENVIRONMENT=SIM` for development and testing
2. **Separate Credentials**: Use different API credentials for SIM and LIVE environments
3. **Environment-Specific Configuration**: Maintain separate configuration for each environment
4. **Testing**: Thoroughly test in SIM environment before using LIVE environment

### Application Security

1. **Principle of Least Privilege**: Grant only the necessary OAuth2 scopes (MarketData, ReadAccount, Trade, etc.)
2. **Input Validation**: Validate all inputs (symbols, quantities, prices) before making API calls
3. **Error Message Handling**: Don't expose sensitive information in error messages to end users
4. **Audit Logging**: Log all trading operations (orders, positions) for audit purposes
5. **Rate Limiting**: Implement rate limiting to prevent excessive API calls
6. **Monitoring**: Monitor for suspicious activity (unexpected orders, large position changes, etc.)

### Development Best Practices

1. **Use SIM Environment for Development**: Never use LIVE credentials during development
2. **Separate Test Accounts**: Use separate test accounts for integration testing
3. **Code Review**: Review all code changes that handle credentials or authentication
4. **Dependency Updates**: Keep dependencies up to date to address security vulnerabilities
5. **Security Scanning**: Use security scanning tools to identify potential vulnerabilities

## Additional Resources

### Documentation

- **Library README**: See `library/README.md` for library overview and quick start
- **Specification**: See `docs/SPECIFICATION.md` for detailed API specification and architecture
- **REST API Integration Guide**: See `docs/REST_API_INTEGRATION.md` for REST API integration instructions
- **OpenAPI Specification**: See `server/openapi.yaml` for complete API schema definitions

### Code Examples

- **Command-Line Examples**: See `library/cmd/` directory for example implementations:
  - `acct.go`: Account information retrieval
  - `balance.go`: Balance queries
  - `pos.go`: Position queries
  - `trx.go`: Transaction/order queries
  - `quote.go`: Market data queries

### TradeStation API

- **TradeStation Developer Portal**: Official TradeStation API documentation and developer resources
- **API Endpoints**: The library uses TradeStation's REST API endpoints (see `library/api.go` for base URLs)

### Related Documentation

- **Go Documentation**: [Go Documentation](https://golang.org/doc/)
- **OAuth2**: [OAuth 2.0 Specification](https://oauth.net/2/)
- **Context Package**: [Go context package](https://pkg.go.dev/context) for cancellation and timeouts

### Support

For issues, questions, or contributions:
1. Review this documentation and code examples
2. Check the OpenAPI specification for API details
3. Review existing issues and discussions
4. Report bugs or request features through appropriate channels
