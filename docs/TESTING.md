# Testing Guide

## Test Organization

Tests in `tradestation-go` follow Go best practices for code and test segregation.

### Structure

```
library/
├── account_info.go              # Source code
├── account_info_test.go          # Unit tests (same package)
├── account_info_integration_test.go  # Integration tests (build tag)
├── testhelpers.go                # Shared test helpers
├── client.go                      # Source code
├── client_test.go                 # Unit tests (to be created)
└── ...
```

### Test Types

#### Unit Tests (`*_test.go`)
- **Location**: Same directory as source code (`library/`)
- **Package**: Same package as source (`package tradestation`)
- **Purpose**: Fast, isolated tests using mocks
- **Access**: Can test unexported functions
- **Run**: `go test ./library/...`

#### Integration Tests (`*_integration_test.go`)
- **Location**: Same directory as source code (`library/`)
- **Package**: Same package as source (`package tradestation`)
- **Build Tag**: `//go:build integration`
- **Purpose**: Tests against real TradeStation API
- **Requirements**: TradeStation API credentials
- **Run**: `go test -tags=integration ./library/...`

#### Test Helpers (`testhelpers.go`)
- **Location**: `library/testhelpers.go`
- **Purpose**: Shared mocks, fakes, and test utilities
- **Not compiled**: Excluded from production builds

## Running Tests

### Unit Tests Only
```bash
cd tradestation-go
go test ./library/...
```

### Integration Tests Only
```bash
cd tradestation-go
go test -tags=integration ./library/...
```

### All Tests
```bash
cd tradestation-go
go test -tags=integration ./library/...
```

### With Verbose Output
```bash
go test -v ./library/...
go test -tags=integration -v ./library/...
```

### With Coverage
```bash
go test -cover ./library/...
go test -tags=integration -cover ./library/...
```

### Coverage Report
```bash
go test -coverprofile=coverage.out ./library/...
go tool cover -html=coverage.out
```

## Test Helpers

### Available Helpers

Located in `library/testhelpers.go`:

- `fixedClock` - Provides fixed time for deterministic tests
- `fakeAccount` - Mock implementation of `BrokerageAccount`
- `fakeClient` - Mock implementation of `BrokerageClient`
- `systemClock` - Real clock for integration tests

### Usage Example

```go
func TestSomething(t *testing.T) {
    // Use test helpers
    clock := fixedClock{now: time.Now()}
    account := &fakeAccount{
        id: "TEST123",
        balance: &ts.Balance{...},
    }
    client := &fakeClient{accounts: []BrokerageAccount{account}}
    
    // Test your code
    svc := NewService(client, clock)
    result, err := svc.DoSomething(context.Background())
    // Assertions...
}
```

## Adding New Tests

### 1. Unit Test

Create `library/<source_file>_test.go`:

```go
package tradestation

import (
    "context"
    "testing"
)

func TestFunctionName(t *testing.T) {
    // Test implementation
}
```

### 2. Integration Test

Create `library/<source_file>_integration_test.go`:

```go
//go:build integration

package tradestation

import (
    "context"
    "testing"
)

func TestFunctionNameIntegration(t *testing.T) {
    // Integration test implementation
}
```

### 3. Test Helper

Add to `library/testhelpers.go` if reusable:

```go
// newHelper creates a test helper
func newHelper() *helper {
    return &helper{}
}
```

## Best Practices

1. **One test file per source file**: `account_info.go` → `account_info_test.go`
2. **Fast unit tests**: Use mocks, avoid I/O, keep under 100ms
3. **Build tags for integration**: Use `//go:build integration`
4. **Table-driven tests**: For multiple scenarios
5. **Test both success and error cases**
6. **Use test helpers**: Extract common setup to `testhelpers.go`
7. **Clear test names**: `TestFunctionName_Scenario_ExpectedResult`
8. **Isolated tests**: Each test should be independent

## Example Test Structure

```go
package tradestation

import (
    "context"
    "testing"
    "time"
)

func TestAccountSnapshot_WithValidData_ReturnsSnapshot(t *testing.T) {
    // Arrange
    now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
    account := &fakeAccount{
        id: "TEST123",
        balance: &ts.Balance{...},
    }
    client := &fakeClient{accounts: []BrokerageAccount{account}}
    svc := NewAccountInfoService(client, fixedClock{now: now})
    
    // Act
    snapshot, err := svc.GetSnapshot(context.Background())
    
    // Assert
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if snapshot == nil {
        t.Fatal("expected snapshot, got nil")
    }
    // More assertions...
}

func TestAccountSnapshot_WithError_ReturnsError(t *testing.T) {
    // Test error case
}
```

## CI/CD Integration

### GitHub Actions Example

```yaml
- name: Run unit tests
  run: go test ./library/...

- name: Run integration tests
  run: go test -tags=integration ./library/...
  env:
    TRADESTATION_API_KEY: ${{ secrets.TRADESTATION_API_KEY }}
    TRADESTATION_SECRET: ${{ secrets.TRADESTATION_SECRET }}
    TRADESTATION_ACCOUNT_ID: ${{ secrets.TRADESTATION_ACCOUNT_ID }}
```

## Troubleshooting

### Integration Tests Skipped

If integration tests are skipped, check:
- Build tag is present: `//go:build integration`
- Running with tag: `go test -tags=integration`
- Credentials are set in environment

### Test Helpers Not Found

If test helpers are not found:
- Ensure `testhelpers.go` is in `library/` directory
- Check package name matches: `package tradestation`
- Verify file is not excluded by build tags

