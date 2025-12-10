# TradeStation Go - Broker Manager

Low-level broker manager service for TradeStation API interactions.

## Structure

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
│   ├── dashboard.go  # Dashboard UI
│   └── ...           # Server and UI code
│
├── cmd/              # Executables
│   └── broker-manager/
│
├── docs/             # Documentation
└── test/             # Tests
```

## Components

### Library (`library/`)
Single solid library covering all TradeStation API functionality:
- Authentication (OAuth2)
- Order execution (single, bracket, OCO)
- Account and position queries
- Market data (quotes, bars, streaming)
- Symbol-level concurrency control
- Order deduplication

### Server (`server/`)
HTTP server providing:
- REST API endpoints for broker operations
- Information screens/dashboard
- Real-time updates via WebSocket
- Health checks

## Usage

See `docs/SPECIFICATION.md` for detailed API documentation.

## Development

The library and server are separate components:
- `library/` - Pure TradeStation API client (no HTTP)
- `server/` - HTTP layer that uses the library

This separation allows:
- Using the library directly in other applications
- Testing the library independently
- Running the server as a standalone service

