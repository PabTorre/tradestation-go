# Quickstart: Integration Instructions Test Scenarios

**Feature**: Integration Instructions  
**Date**: 2026-01-14

## Overview

This quickstart document defines test scenarios and examples that will be used in the integration guides. These scenarios validate that the documentation is complete and accurate.

## Library Integration Test Scenarios

### Scenario 1: First-Time Integration (15-minute target)

**Objective**: Validate that a developer can integrate the library and make their first API call within 15 minutes.

**Steps**:
1. Install Go (if not already installed)
2. Create new Go module
3. Install library: `go get tradestation-go`
4. Set environment variables (TRADESTATION_API_KEY, TRADESTATION_SECRET, TRADESTATION_ACCOUNT_ID, TRADING_ENVIRONMENT)
5. Write minimal code to create client
6. Authenticate
7. Make first API call (e.g., get account balance)

**Success Criteria**: Developer completes all steps and makes successful API call within 15 minutes.

**Code Example** (to be included in guide):
```go
package main

import (
    "context"
    "fmt"
    "log"
    "tradestation-go"
)

func main() {
    // Create client (uses environment variables)
    client, err := tradestation.NewClient()
    if err != nil {
        log.Fatal(err)
    }

    // Authenticate
    ctx := context.Background()
    _, err = client.Authorize(ctx, tradestation.AuthOptions{})
    if err != nil {
        log.Fatal(err)
    }

    // Get account balance
    accountID := "YOUR_ACCOUNT_ID"
    balance, err := client.GetAccountBalances(ctx, accountID)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Account Balance: $%.2f\n", balance.CashBalance)
}
```

### Scenario 2: Authentication Flow

**Objective**: Validate authentication documentation is clear and complete.

**Steps**:
1. Understand OAuth2 flow
2. Initialize client
3. Handle authentication (with and without browser)
4. Handle token refresh
5. Handle authentication errors

**Success Criteria**: Developer understands and can implement authentication correctly.

### Scenario 3: Common Operations

**Objective**: Validate that all major operations are documented with examples.

**Operations to Document**:
- Get accounts
- Get account balances
- Get positions
- Get orders
- Place single order
- Place bracket order
- Place OCO order
- Cancel order
- Get quotes
- Error handling for each operation

**Success Criteria**: All operations have complete, runnable examples.

### Scenario 4: Error Handling

**Objective**: Validate error handling documentation.

**Scenarios**:
- Invalid credentials
- Network errors
- API errors
- Authentication errors
- Order placement errors

**Success Criteria**: All error scenarios are documented with examples and solutions.

## REST API Integration Test Scenarios

### Scenario 1: First-Time Integration (15-minute target)

**Objective**: Validate that a developer can make their first authenticated API call within 15 minutes.

**Steps**:
1. Get API base URL
2. Understand authentication flow
3. Make authentication request (POST /api/v1/auth)
4. Complete OAuth2 flow
5. Make first authenticated API call (e.g., GET /api/v1/accounts)

**Success Criteria**: Developer completes all steps and makes successful API call within 15 minutes.

**HTTP Example** (to be included in guide):
```bash
# Step 1: Check auth status
curl http://localhost:3000/api/v1/auth/status

# Step 2: Authenticate (if needed)
curl -X POST http://localhost:3000/api/v1/auth

# Step 3: Make authenticated API call
curl http://localhost:3000/api/v1/accounts
```

### Scenario 2: Authentication Error Handling

**Objective**: Validate 401 error handling with auth_url is documented.

**Steps**:
1. Make API call without authentication
2. Receive 401 response with auth_url
3. Extract auth_url from response
4. Handle authentication flow
5. Retry original request

**Success Criteria**: Developer understands and can implement 401 error handling correctly.

**HTTP Example** (to be included in guide):
```bash
# Request without auth
curl -v http://localhost:3000/api/v1/accounts

# Response:
# HTTP/1.1 401 Unauthorized
# {
#   "error": "authentication_required",
#   "error_description": "Authentication is required to access this resource",
#   "auth_url": "https://signin.tradestation.com/authorize?..."
# }
```

### Scenario 3: Common Operations

**Objective**: Validate that all major operations are documented with HTTP examples.

**Operations to Document**:
- GET /api/v1/accounts
- GET /api/v1/accounts/{id}
- GET /api/v1/accounts/{id}/balances
- GET /api/v1/accounts/{id}/positions
- GET /api/v1/accounts/{id}/orders
- GET /api/v1/orders/{id}
- POST /api/v1/orders
- DELETE /api/v1/orders/{id}
- Error handling for each operation

**Success Criteria**: All operations have complete HTTP request/response examples.

### Scenario 4: Error Handling

**Objective**: Validate error handling documentation.

**Scenarios**:
- 401 Unauthorized (with auth_url)
- 400 Bad Request
- 404 Not Found
- 500 Internal Server Error
- Network errors
- Rate limiting

**Success Criteria**: All error scenarios are documented with HTTP examples and solutions.

## Documentation Validation Checklist

Before considering the guides complete:

- [ ] All test scenarios can be followed successfully
- [ ] All code examples are tested and runnable
- [ ] All HTTP examples are tested and accurate
- [ ] All links to external resources work
- [ ] Troubleshooting section addresses common issues
- [ ] Security best practices are clearly stated
- [ ] Configuration requirements are complete
- [ ] Authentication flows are clearly explained
- [ ] Error handling is comprehensive
- [ ] Quick start sections enable 15-minute integration goal

## Testing the Guides

1. Follow library integration guide from scratch
2. Follow REST API integration guide from scratch
3. Verify all code examples work
4. Verify all HTTP examples work
5. Test troubleshooting scenarios
6. Validate all links and references
7. Measure time-to-first-API-call (target: 15 minutes)
