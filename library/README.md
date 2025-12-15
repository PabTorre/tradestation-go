# TradeStation Go Library

A clean, independent Go library for interacting with the TradeStation API. This library provides:

- **Authentication**: OAuth2 authentication with TradeStation
- **Order Management**: Place single, bracket, and OCO orders
- **Account Information**: Retrieve balances, positions, and orders
- **Market Data**: Real-time quotes and historical bar data
- **Concurrency Control**: Symbol-level mutex for safe concurrent order placement

## Features

- ✅ Independent implementation (no external dependencies on penny-vault)
- ✅ Full TradeStation API coverage
- ✅ Thread-safe order placement
- ✅ Comprehensive error handling
- ✅ Well-tested with unit and integration tests

## Installation

```bash
go get tradestation-go
```

## Quick Start

```go
package main

import (
    "tradestation-go"
)

func main() {
    // Create client
    client, err := tradestation.NewClient(
        tradestation.WithAPIKey("your-api-key"),
        tradestation.WithSecret("your-secret"),
        tradestation.WithAccountID("your-account-id"),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Get account balance
    balance, err := client.GetBalance()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Cash Balance: $%.2f\n", balance.CashBalance)
}
```

## License

MIT License - see [LICENSE](../LICENSE) file for details.
