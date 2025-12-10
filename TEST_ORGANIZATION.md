# Test Organization Summary

## Structure

Tests are organized following Go best practices:

```
library/
├── account_info.go                    # Source code
├── account_info_test.go                # Unit tests (same package)
├── account_info_integration_test.go    # Integration tests (build tag)
├── testhelpers.go                      # Shared test helpers
├── client.go                           # Source code
├── (other source files...)
└── (corresponding test files...)
```

## Key Principles

1. **Same Package**: Tests are in the same package as source code (`package tradestation`)
   - Allows testing unexported functions
   - Keeps tests close to code

2. **Build Tags**: Integration tests use `//go:build integration`
   - Separates unit tests from integration tests
   - Allows running tests independently

3. **Test Helpers**: Shared utilities in `testhelpers.go`
   - Mocks, fakes, and helper functions
   - Not included in production builds

4. **Naming Convention**: 
   - Unit tests: `<source_file>_test.go`
   - Integration tests: `<source_file>_integration_test.go`
   - Test helpers: `testhelpers.go`

## Test Files

### Current Tests
- `library/account_info_test.go` - Unit tests for account info
- `library/account_info_integration_test.go` - Integration tests for account info
- `library/testhelpers.go` - Shared test helpers (mocks, fakes)

### Test Helpers Available
- `fixedClock` - Fixed time for deterministic tests
- `fakeAccount` - Mock BrokerageAccount implementation
- `fakeClient` - Mock BrokerageClient implementation
- `systemClock` - Real clock for integration tests

## Running Tests

```bash
# Unit tests only
go test ./library/...

# Integration tests only
go test -tags=integration ./library/...

# All tests
go test -tags=integration ./library/...

# With coverage
go test -cover ./library/...
```

## Documentation

- `docs/TESTING.md` - Complete testing guide
- `test/README.md` - Test directory documentation

