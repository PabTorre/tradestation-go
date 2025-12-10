# Test Organization

This directory contains shared test utilities and integration test helpers that may be used across multiple test files.

## Test Structure

Following Go best practices:

### Unit Tests
- Located in `library/*_test.go` files
- Same package as source code (can test unexported functions)
- Use mocks and test helpers from `testhelpers.go`
- Run with: `go test ./library/...`

### Integration Tests
- Located in `library/*_integration_test.go` files
- Same package as source code
- Use build tag `//go:build integration`
- Require real TradeStation API credentials
- Run with: `go test -tags=integration ./library/...`

### Test Helpers
- Located in `library/testhelpers.go`
- Shared test utilities (mocks, fakes, helpers)
- Not included in build (no `_test.go` suffix)

## Running Tests

### Unit Tests Only
```bash
go test ./library/...
```

### Integration Tests Only
```bash
go test -tags=integration ./library/...
```

### All Tests
```bash
go test -tags=integration ./library/...
```

### With Coverage
```bash
go test -cover ./library/...
go test -tags=integration -cover ./library/...
```

## Test Files

- `library/testhelpers.go` - Shared test helpers and mocks
- `library/account_info_test.go` - Unit tests for account_info.go
- `library/account_info_integration_test.go` - Integration tests for account_info.go

## Adding New Tests

1. **Unit Test**: Create `library/<source_file>_test.go` in the same package
2. **Integration Test**: Create `library/<source_file>_integration_test.go` with `//go:build integration`
3. **Test Helper**: Add to `library/testhelpers.go` if reusable

## Best Practices

1. Keep unit tests fast and isolated
2. Use build tags for integration tests
3. Extract common test helpers to `testhelpers.go`
4. One test file per source file
5. Test both success and error cases
6. Use table-driven tests for multiple scenarios

