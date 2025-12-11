# Swagger API Comparison: tradestation-go (3000) vs Earnings Chaser (3001)

## Overview

**tradestation-go (port 3000)**: Low-level broker manager service focused on TradeStation API interactions
- OpenAPI 3.0.3
- Version: 1.0.0
- Title: "TradeStation Go API"
- Focus: Brokerage operations (accounts, orders, positions, auth)

**Earnings Chaser (port 3001)**: Full workflow automation service with strategies and market data
- OpenAPI 3.0.1
- Version: 1.1.0
- Title: "Earnings Chaser Workflow API"
- Focus: Complete trading workflow (strategies, opportunities, market data, position management)

---

## Expected Differences (By Design)

### 1. **API Path Prefix**
- **3000**: `/api/v1/` (lowercase)
- **3001**: `/API/v1/` (uppercase)

### 2. **Service Scope**
- **3000**: Broker manager only - no strategies, no market data, no opportunities
- **3001**: Full workflow service - includes strategies, opportunities, market data, position management

### 3. **Health Endpoint**
- **3000**: `/api/v1/health` and `/health`
- **3001**: `/API/v1/healthz`

---

## Endpoints Comparison

### Endpoints ONLY in tradestation-go (3000)

#### Account Management (More Granular)
- `GET /api/v1/accounts/{accountId}` - Raw account data (debug endpoint)
- `GET /api/v1/accounts/{accountId}/balances` - Current balances (not BOD)
- `GET /api/v1/accounts/{accountId}/orders` - Orders for specific account
- `GET /api/v1/accounts/{accountId}/positions` - Positions for specific account
- `GET /api/v1/accounts/{accountId}/positions/{symbol}` - Specific position by symbol

#### Auth Management
- `GET /api/v1/auth/status` - Auth status endpoint (separate from health)
- `GET /api/v1/auth` - HTML auth page (GET method)

#### Status
- `GET /api/v1/status` - Connection and auth status

#### Order Management (Simpler)
- `GET /api/v1/orders/{orderId}` - Get single order by ID
- `POST /api/v1/orders` - Place single order
- `DELETE /api/v1/orders/{orderId}` - Cancel order by ID

#### Root/UI
- `GET /` - Home page
- `GET /health` - Non-versioned health check

---

### Endpoints ONLY in Earnings Chaser (3001)

#### Market Data (Not in tradestation-go)
- `GET /API/v1/quotes/{symbol}` - Get quote
- `GET /API/v1/marketdata/bars/{symbol}` - Historical bars
- `GET /API/v1/marketdata/symbols/{symbols}` - Symbol information
- `GET /API/v1/marketdata/options/expirations/{underlying}` - Option expirations
- `GET /API/v1/marketdata/options/strikes/{underlying}` - Option strikes
- `GET /API/v1/marketdata/options/spreadtypes` - Option spread types
- `GET /API/v1/stream/marketdata/bars/{symbol}` - Stream bars (SSE)
- `GET /API/v1/stream/marketdata/quotes/{symbols}` - Stream quotes (SSE)

#### Strategies (Not in tradestation-go)
- `GET /API/v1/strategies` - List strategies
- `GET /API/v1/strategies/{strategy_id}` - Strategy details
- `GET /API/v1/strategies/{strategy_id}/position_manager` - Position manager view
- `GET /API/v1/strategies/{strategy_id}/position_manager/{ticker}` - Position plan
- `GET /API/v1/strategies/{strategy_id}/position_manager/{ticker}/analysis` - Analysis

#### Opportunities (Not in tradestation-go)
- `GET /API/v1/opportunities` - Entry opportunities
- `GET /API/v1/opportunities/{ticker}` - Opportunity details

#### Order Management (More Advanced)
- `GET /API/v1/orders/historical` - Historical orders
- `POST /API/v1/orders/confirm` - Preview order cost
- `POST /API/v1/orders/confirm-group` - Preview group order costs
- `POST /API/v1/orders/group` - Place normal group order (NORMAL type)
- `DELETE /API/v1/orders/cancel` - Cancel order (query param or body)
- `DELETE /API/v1/orders/cancel-all` - Cancel all open orders

#### Account Management (Different Structure)
- `GET /API/v1/accounts/{accountID}/balances/bod` - Beginning-of-day balances only
- `GET /API/v1/accounts` - Account snapshot (consolidated view)

#### Positions (Different Structure)
- `GET /API/v1/positions` - Consolidated positions (with strategy filtering)
- `GET /API/v1/positions/{ticker}` - Position details by ticker (not account-specific)

---

### Endpoints in BOTH (But May Differ)

#### Auth
- **3000**: `POST /api/v1/auth` - Initiate auth
- **3001**: `POST /API/v1/auth` - Authorize or refresh

#### Accounts
- **3000**: `GET /api/v1/accounts` - List accounts
- **3001**: `GET /API/v1/accounts` - Account snapshot (more detailed)

#### Orders
- **3000**: `POST /api/v1/orders/bracket` - Place bracket order
- **3001**: `POST /API/v1/orders/bracket` - Place bracket order (BRK type)

- **3000**: `POST /api/v1/orders/oco` - Place OCO order
- **3001**: `POST /API/v1/orders/oco` - Place OCO order group

---

## Tags Comparison

### Tags in tradestation-go (3000)
- Health
- Status
- Authentication
- Accounts
- Positions
- Orders
- Debug

### Tags in Earnings Chaser (3001)
- Health
- Authentication
- Market Data
- Options
- Orders
- Accounts & Positions
- Strategies
- Opportunities
- Position Manager

---

## Schema Differences

### Schemas ONLY in tradestation-go (3000)
- `AuthStatus` - Auth status with token expiration details
- `AccountInfo` - Basic account information
- `Balance` - Account balance details
- `Position` - Position information
- `Order` - Order details
- `OrderRequest` - Order request structure
- `BracketOrderRequest` - Bracket order request
- `OrderResult` - Order result

### Schemas ONLY in Earnings Chaser (3001)
- `HealthResponse` - Health check response
- `OrdersRequest` - Orders request (from signal server)
- `IncomingOrder` - Incoming order format
- `OrdersResponse` - Orders response
- `PositionsResponse` - Positions response
- `PositionDetail` - Detailed position info
- `AccountSnapshot` - Account snapshot
- `AccountDetail` - Account details
- `OrderDetail` - Detailed order info
- `OrderLegDetail` - Order leg details
- `BalanceDetail` - Balance details
- `SnapshotTotals` - Snapshot totals
- `OrderRequest` - Order request (different structure)
- `OrderResponse` - Order response
- `OrderLegResponse` - Order leg response
- `GroupOrderResponse` - Group order response
- `CancelOrderRequest` - Cancel order request
- `CancelOrderResponse` - Cancel order response
- `CancelAllOrdersResponse` - Cancel all orders response
- `OrderConfirm` - Order confirmation
- `QuoteData` - Quote data
- `Bar` - Bar/candle data
- `Symbol` - Symbol information
- `OptionExpiration` - Option expiration
- `OptionStrike` - Option strike
- `OptionSpreadType` - Option spread type
- `Strategy` - Strategy information
- `Opportunity` - Opportunity/entry signal
- `OpportunitiesResponse` - Opportunities response
- `OrderInfo` - Order info
- `PositionDetailResponse` - Position detail response

---

## Key Architectural Differences

### 1. **Account-Centric vs Strategy-Centric**
- **3000**: Account-centric API - operations scoped to specific accounts
- **3001**: Strategy-centric API - operations scoped to strategies and opportunities

### 2. **Order Placement**
- **3000**: Direct order placement - simple, broker-focused
- **3001**: Order placement with confirmation, preview, and signal server integration

### 3. **Position Management**
- **3000**: Account-level positions - `GET /api/v1/accounts/{accountId}/positions`
- **3001**: Strategy-level positions - `GET /API/v1/positions` with strategy filtering

### 4. **Market Data**
- **3000**: No market data endpoints (broker manager only)
- **3001**: Full market data suite (quotes, bars, symbols, options, streaming)

### 5. **Workflow Features**
- **3000**: No workflow features (pure broker manager)
- **3001**: Strategies, opportunities, position management, auto-submit

---

## Summary

**tradestation-go (3000)** is a focused broker manager with:
- ✅ Account-specific operations
- ✅ Direct order placement
- ✅ Auth management
- ✅ Basic health/status
- ❌ No market data
- ❌ No strategies
- ❌ No opportunities
- ❌ No position management workflows

**Earnings Chaser (3001)** is a complete workflow service with:
- ✅ Market data (quotes, bars, options, streaming)
- ✅ Strategy management
- ✅ Opportunity/entry signal management
- ✅ Position management workflows
- ✅ Order confirmation/preview
- ✅ Historical orders
- ✅ Consolidated views across accounts
- ❌ Less granular account-specific operations

These differences are **expected** and **by design** - tradestation-go is meant to be a low-level broker manager, while Earnings Chaser is the full workflow automation service.

