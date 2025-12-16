# TradeStation Go UI Enhancement Plan

## Executive Summary

This plan outlines the development of professional, brokerage-focused management pages for `tradestation-go` (port 3000). The goal is to create a polished interface that allows users to test endpoints, monitor account status, manage orders, and visualize market data—all while maintaining a clean, professional aesthetic that impresses clients.

## Analysis of 3001 Server Pages

### Current 3001 Pages (Earnings Chaser)
1. **Home (`/`)** - Dashboard with cards linking to Risk Monitor, Order Management, API Docs
2. **Risk Monitor (`/risk`)** - Strategy-focused risk visualization (not needed for 3000)
3. **Order Management (`/orders`)** - Comprehensive order table with filtering (ADAPT for 3000)
4. **Positions (`/positions`)** - Position listing (ADAPT for 3000)
5. **Accounts (`/accounts`)** - Account snapshot (ADAPT for 3000)
6. **Auth (`/auth`)** - Authentication page (COPY to 3000)
7. **API Docs (`/API/`)** - Swagger UI (ALREADY EXISTS in 3000)

### Key Features from 3001 to Adapt
- **Order Management Page**: Filterable table with status badges, real-time updates, cancel actions
- **Account Snapshot**: Multi-account view with balances, positions, orders summary
- **Navigation Bar**: Consistent nav with auth status indicator
- **Dark Theme**: Professional dark color scheme with accent colors
- **Real-time Updates**: Auto-refresh for orders, positions, quotes

## Proposed Pages for 3000 (TradeStation Go)

### 1. Enhanced Home Dashboard (`/`)
**Purpose**: Central hub for brokerage connection management

**Features**:
- **Connection Status Card**: 
  - Auth status (Access Token, Refresh Token)
  - Last refresh time
  - Connection health indicator
  - Quick auth button
- **Account Summary Cards**:
  - Total accounts linked
  - Total buying power across accounts
  - Total equity
  - Total open positions
  - Total open orders
- **Quick Actions**:
  - Test Market Data (opens market data tester)
  - View Orders
  - View Positions
  - View Accounts
- **Recent Activity Feed**:
  - Last 10 orders placed/cancelled
  - Recent position changes
  - API endpoint calls (if logging enabled)

**Design**: Card-based layout with gradient background, similar to 3001 but focused on brokerage metrics

---

### 2. Account Snapshot Page (`/accounts`)
**Purpose**: Comprehensive view of all TradeStation accounts

**Features**:
- **Account List**:
  - Account ID, Type, Alias
  - Current balances (Buying Power, Cash, Equity, Market Value)
  - P&L indicators (Today's P&L, Unrealized P&L)
  - Position count
  - Open order count
- **Account Detail View** (expandable):
  - Full balance breakdown
  - All positions for that account
  - All orders for that account
  - Raw JSON view (for debugging)
- **Aggregate Summary**:
  - Total across all accounts
  - Visual charts (pie chart for account distribution, bar chart for P&L)
- **Actions**:
  - Refresh all accounts
  - Export account data
  - View raw API response

**Design**: Table with expandable rows, summary cards at top, professional data visualization

---

### 3. Order Management Page (`/orders`)
**Purpose**: View, filter, and manage all orders (1:1 copy from 3001, adapted for brokerage focus)

**Features**:
- **Filtering**:
  - By account (multi-select)
  - By status (multi-select: OPEN, FILLED, CANCELLED, etc.)
  - By symbol
  - By order type (Market, Limit, StopMarket, StopLimit)
  - By side (BUY, SELL, etc.)
  - By date range
- **Order Table**:
  - Order ID (clickable to view details)
  - Account
  - Symbol
  - Order Type
  - Side
  - Quantity (Ordered/Filled/Remaining)
  - Price (Limit/Stop/Filled)
  - Status (with color-coded badges)
  - Opened/Closed timestamps
  - Actions (Cancel button for open orders)
- **Status Summary**:
  - Count of orders by status
  - Visual status distribution chart
- **Real-time Updates**:
  - Auto-refresh every 5 seconds
  - Manual refresh button
  - Last updated timestamp
- **Bulk Actions**:
  - Cancel all open orders (with confirmation)
  - Export orders to CSV/JSON

**Design**: Professional table with sticky header, status badges, action buttons, filter sidebar

---

### 4. Positions Page (`/positions`)
**Purpose**: View all open positions across accounts

**Features**:
- **Position Table**:
  - Account
  - Symbol
  - Quantity
  - Average Price
  - Current Price (from market data)
  - Market Value
  - Unrealized P&L (with color coding: green for profit, red for loss)
  - Asset Type
  - Long/Short indicator
- **Filtering**:
  - By account
  - By symbol
  - By P&L (profit/loss)
  - By asset type
- **Summary Cards**:
  - Total positions
  - Total market value
  - Total unrealized P&L
  - Largest position
  - Largest gain/loss
- **Position Details** (expandable):
  - Full position details
  - Related orders
  - Price history chart (if market data available)

**Design**: Clean table with P&L highlighting, summary metrics, expandable details

---

### 5. Market Data Tester (`/marketdata`)
**Purpose**: Interactive tool to test market data endpoints

**Features**:
- **Quote Tester**:
  - Symbol input (single or comma-separated)
  - Real-time quote display (Last, Bid, Ask, Volume)
  - Last updated timestamp
  - Stream toggle (SSE connection)
- **Historical Bars Tester**:
  - Symbol input
  - Interval selector (1min, 5min, 15min, Daily, Weekly, Monthly)
  - Date range picker
  - Bars back selector
  - Chart visualization (candlestick/line chart)
  - Data table with export option
- **Symbol Info Tester**:
  - Symbol input (comma-separated)
  - Display: Description, Exchange, Category, SubCategory
- **Options Data Tester**:
  - Underlying symbol input
  - Expirations list
  - Strikes list
  - Spread types list
- **Streaming Tester**:
  - Real-time quote stream (SSE)
  - Real-time bar stream (SSE)
  - Connection status indicator
  - Message log

**Design**: Tabbed interface with input forms, real-time data displays, charts, and export options

---

### 6. Order Placement Tester (`/orders/test`)
**Purpose**: Interactive form to test order placement endpoints

**Features**:
- **Single Order Form**:
  - Account selector
  - Symbol input
  - Quantity input
  - Order type selector (Market, Limit, StopMarket, StopLimit)
  - Trade action (BUY, SELL, BUYTOCOVER, SELLSHORT)
  - Price inputs (Limit, Stop)
  - Time in force selector
  - Preview button (calls `/api/v1/orders/confirm`)
  - Place order button
- **Bracket Order Form**:
  - Entry price
  - Stop price
  - Target price
  - Preview and place
- **OCO Order Form**:
  - Multiple orders
  - Preview and place
- **Group Order Form**:
  - Multiple orders
  - Preview and place
- **Order History**:
  - Recent test orders
  - Status tracking
  - Cancel option

**Design**: Multi-step form with validation, preview modal, success/error notifications

---

### 7. Enhanced Auth Page (`/auth`)
**Purpose**: Authentication management (1:1 copy from 3001, adapted)

**Features**:
- **Auth Status Display**:
  - Access token status (Valid/Invalid, expiration time)
  - Refresh token status (Present/Missing, last update)
  - Authorization URL (if needed)
- **Auth Actions**:
  - Initiate auth button
  - Force re-auth button
  - Token refresh button
- **Auth History**:
  - Last successful auth timestamp
  - Token refresh history
- **Debug Info**:
  - Raw auth status JSON
  - Token expiration countdown

**Design**: Status cards, action buttons, debug panel (collapsible)

---

### 8. API Endpoint Tester (`/api/test`)
**Purpose**: Interactive Swagger-like interface for testing all endpoints

**Features**:
- **Endpoint List**:
  - All `/api/v1/` endpoints organized by category
  - GET, POST, DELETE methods
  - Parameter inputs
  - Request body editor (JSON)
  - Execute button
  - Response display (formatted JSON)
  - Response time indicator
- **Request History**:
  - Save requests
  - Replay requests
  - Export request/response pairs
- **Collections**:
  - Pre-built request sets (e.g., "Get all account data")
  - Run collections
  - Save custom collections

**Design**: Split-pane interface (endpoints on left, request/response on right), similar to Postman

---

## Design System

### Color Palette
```css
:root {
  --bg: #05060a;              /* Deep dark background */
  --panel: #0f111a;           /* Card/panel background */
  --panel-alt: #161829;       /* Alternate panel */
  --text: #f4f5fb;            /* Primary text */
  --muted: #8b93b7;           /* Secondary text */
  --accent: #6c7bff;          /* Primary accent (blue) */
  --positive: #5ce3b9;        /* Profit/success (green) */
  --warning: #ffb347;         /* Warning (orange) */
  --danger: #ff6b8a;          /* Loss/error (red) */
  --border: rgba(255,255,255,.05); /* Subtle borders */
}
```

### Typography
- **Font**: Space Grotesk (from Google Fonts)
- **Headings**: Bold, larger sizes with letter-spacing
- **Body**: Regular weight, readable line-height
- **Code**: Monospace for JSON/data displays

### Components
- **Cards**: Rounded corners (1.25rem), subtle borders, hover effects
- **Buttons**: Rounded (999px for pills, 0.5rem for regular), accent colors
- **Tables**: Clean borders, hover states, sticky headers
- **Badges**: Rounded pills with color coding
- **Forms**: Clean inputs with focus states
- **Modals**: Dark overlay, centered panel
- **Charts**: Dark theme, accent colors for data

### Animations
- **Transitions**: 0.2s ease for hover states
- **Loading**: Skeleton loaders, spinners
- **Notifications**: Slide-in from top, auto-dismiss

---

## Navigation Structure

### Main Navigation Bar
```
[Home] [Accounts] [Orders] [Positions] [Market Data] [API Test] [API Docs] [Auth Status: ✓] [Auth Button]
```

### Page-Specific Navigation
- **Accounts**: Tabs for "All Accounts", "Account Details", "Raw Data"
- **Orders**: Tabs for "All Orders", "Open Orders", "Filled Orders", "Cancelled Orders"
- **Market Data**: Tabs for "Quotes", "Bars", "Symbols", "Options", "Streaming"

---

## Implementation Phases

### Phase 1: Foundation (Week 1) ✅ COMPLETE
- [x] Enhanced navigation bar with auth status
- [x] Home dashboard with connection status
- [x] Account snapshot page (basic)
- [x] Enhanced auth page

**Status**: All Phase 1 tasks completed. The foundation includes:
- Professional dark theme with Space Grotesk font
- Enhanced navigation with real-time auth status
- Home dashboard with connection status cards and account summaries
- Account snapshot page with multi-account view
- Enhanced auth page with status cards and debug panel

### Phase 2: Core Pages (Week 2) ✅ IN PROGRESS
- [x] Order management page (1:1 copy from 3001, adapted)
- [x] Positions page with live quotes for current prices
- [x] Account snapshot enhancements (expandable details)

**Status**: Phase 2 core functionality completed. The order management page includes:
- Comprehensive filtering (account, status, symbol, side, order type)
- Real-time order table with status badges
- Cancel order functionality
- Cancel all open orders
- Status summary with counts
- Auto-refresh every 60 seconds

The positions page now:
- Fetches live quotes for current prices
- Shows P&L percentages
- Displays summary totals (total market value, total unrealized P&L)

The accounts page now includes:
- Expandable account details
- Full balance breakdown
- Positions list per account
- Recent orders list per account
- Today's P&L and unrealized P&L display

### Phase 3: Testing Tools (Week 3) ✅ IN PROGRESS
- [x] Market data tester
- [ ] Order placement tester
- [ ] API endpoint tester

### Phase 4: enhacements 
- [ ] Orders, allow sorting by different columns... maintaining the order groups. 
- [ ] Positions allow column sorting. 


**Status**: Market Data Tester completed. Features include:
- **Quotes Tab**: Test quote fetching for single or multiple symbols with real-time display
- **Historical Bars Tab**: Test bar data with interval/unit selection, Chart.js visualization, and data table
- **Symbol Info Tab**: Get symbol descriptions, exchanges, categories, and subcategories
- **Options Tab**: Test option expirations, strikes, and spread types
- **Streaming Tab**: Real-time quote streaming via SSE with connection status indicator and message log
- Tabbed interface with clean navigation
- All endpoints fully functional and tested

### Phase 4: Polish (Week 4)
- [ ] Real-time updates (SSE integration)
- [ ] Charts and visualizations
- [ ] Export functionality
- [ ] Responsive design
- [ ] Performance optimization

---

## Technical Implementation

### Frontend
- **Templates**: Go HTML templates (server-side rendering)
- **JavaScript**: Vanilla JS (no frameworks for simplicity)
- **Charts**: Chart.js or similar lightweight library
- **Styling**: Inline CSS in templates (or separate CSS file)

### Backend
- **Handlers**: Separate handler functions for each page
- **Data Fetching**: Use existing `/api/v1/` endpoints
- **Real-time**: SSE for streaming data
- **Caching**: Optional caching for account snapshots (5-second TTL)

### File Structure
```
server/
  ├── main.go              # Server setup, routing
  ├── handlers.go         # Page handlers
  ├── templates.go         # HTML templates
  ├── nav.go              # Navigation rendering
  ├── marketdata.go       # Market data tester handlers
  ├── ordertester.go      # Order tester handlers
  └── apitester.go        # API tester handlers
```

---

## Success Metrics

1. **Functionality**: All endpoints testable via UI
2. **Usability**: Intuitive navigation, clear data presentation
3. **Performance**: Page load < 1s, real-time updates < 500ms latency
4. **Visual Appeal**: Professional, modern design that impresses clients
5. **Reliability**: No crashes, graceful error handling

---

## Notes

- **Focus**: Brokerage connection management, not strategy logic
- **Scope**: Keep it focused—don't add strategy-specific features
- **Reusability**: Use existing API endpoints, don't duplicate logic
- **Testing**: Each page should be testable independently
- **Documentation**: Inline comments, clear code structure

---

## Future Enhancements (Post-MVP)

- **Dark/Light Theme Toggle**: User preference
- **Customizable Dashboard**: Drag-and-drop widgets
- **Alerts/Notifications**: WebSocket notifications for order fills, errors
- **Historical Data Viewer**: Chart historical orders, positions
- **Export/Import**: Save/load test configurations
- **Multi-Account Comparison**: Side-by-side account comparison
- **Performance Metrics**: API response time tracking, error rates

