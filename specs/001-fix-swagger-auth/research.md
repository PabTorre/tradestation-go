# Research: Fix Swagger Parser Error and Auth Token Refresh

**Feature**: 001-fix-swagger-auth  
**Date**: 2025-01-27

## Research Tasks

### Task 1: OpenAPI YAML Parser Error Analysis

**Question**: What is causing the "bad indentation of a mapping entry" error on line 1122 of `server/openapi.yaml`?

**Findings**:
- Line 1122 contains a `description` field for the `Duration` schema
- The description text is very long and may contain special characters or inconsistent indentation
- YAML parsers are strict about indentation consistency (must use spaces, not tabs, and consistent spacing)
- The error suggests either:
  1. Mixed tabs/spaces in indentation
  2. Inconsistent indentation level
  3. Special characters in the description text causing parsing issues

**Decision**: 
- Validate the YAML file using a YAML linter/validator
- Check for mixed tabs/spaces around line 1122
- Ensure consistent 2-space indentation (OpenAPI standard)
- Verify the description text doesn't contain problematic characters

**Rationale**: YAML is whitespace-sensitive. The parser error indicates a structural issue that must be fixed for Swagger UI to load.

**Alternatives Considered**:
- Converting to JSON format: Rejected - OpenAPI YAML is standard and more readable
- Removing the description: Rejected - Documentation is important for API consumers

### Task 2: Authentication Token Refresh Flow Analysis

**Question**: Why are access tokens expiring every 20 minutes instead of being automatically refreshed?

**Findings**:
- Access tokens expire after ~20 minutes (standard OAuth2 behavior)
- `CheckAuth()` function exists and checks if token expires within 1 minute, then refreshes
- `CheckAuth()` is called in:
  - `/auth/status` endpoint
  - `Authorize()` method
  - But NOT before every API call in library methods
- Library methods like `GetAccounts()`, `GetPositions()`, `PlaceOrder()` make API calls directly without checking/refreshing tokens first
- If 20+ minutes pass without any endpoint calling `CheckAuth()`, tokens expire and API calls fail

**Root Cause**: 
- `CheckAuth()` is not called proactively before API operations
- Library methods assume tokens are valid but don't verify/refresh them
- Token refresh only happens when `/auth/status` is explicitly called or during `Authorize()`

**Decision**:
- Ensure `CheckAuth()` is called before every API operation in library methods
- Add token refresh check at the beginning of all library API methods that make HTTP requests
- Maintain existing refresh logic (refresh when token expires within 1 minute)
- Ensure refresh token is persisted correctly after refresh

**Rationale**: OAuth2 access tokens are short-lived by design. The system must proactively refresh them before expiration to maintain continuous operation. The refresh logic exists but isn't being invoked at the right time.

**Alternatives Considered**:
- Background token refresh goroutine: Rejected - Adds complexity and potential race conditions
- Token refresh on API call failure: Rejected - Causes user-visible errors, poor UX
- Extending token expiration: Rejected - Not possible, controlled by OAuth provider

### Task 3: Token Persistence and State Management

**Question**: How are refresh tokens persisted and updated after refresh?

**Findings**:
- Tokens are stored in encrypted state file via `writeStateFile()`
- Refresh token is also stored in viper config: `viper.Set("auth.refresh_token", token.RefreshToken)`
- `refreshAuth()` updates both `api.token.RefreshToken` and viper config
- `loadStateFile()` loads tokens from encrypted file
- `loadRefreshToken()` loads refresh token from viper and calls `refreshAuth()`

**Potential Issues**:
- If `refreshAuth()` succeeds but `writeStateFile()` fails, tokens may not persist
- If viper config is not saved to disk, refresh token may be lost on restart
- Need to verify both state file and viper are updated atomically

**Decision**:
- Verify `writeStateFile()` is called after successful `refreshAuth()`
- Ensure viper config persistence (if using file-based config)
- Add error handling for state file write failures
- Log state persistence operations for debugging

**Rationale**: Token persistence is critical for maintaining authentication across restarts. Both state file and viper config must be kept in sync.

### Task 4: YAML Validation Tools and Best Practices

**Question**: What tools and practices ensure valid OpenAPI YAML?

**Findings**:
- OpenAPI 3.0.3 specification requires valid YAML syntax
- Common YAML issues:
  - Mixed tabs/spaces (must use consistent spaces)
  - Inconsistent indentation (OpenAPI uses 2-space indentation)
  - Special characters in strings (may need quoting)
  - Line length (long lines may cause issues)
- Validation tools:
  - `swagger-codegen` CLI
  - Online validators (Swagger Editor)
  - `yamllint` for YAML syntax
  - `openapi-validator` npm package

**Decision**:
- Use `yamllint` to check YAML syntax
- Validate against OpenAPI 3.0.3 schema using `swagger-codegen` or online validator
- Fix indentation to consistent 2-space indentation
- Break long description lines if needed (YAML supports multi-line strings)

**Rationale**: Automated validation catches issues before deployment. Consistent formatting prevents future errors.

## Resolved Clarifications

All technical questions resolved. No NEEDS CLARIFICATION markers remain.

## Implementation Approach

1. **OpenAPI Fix**:
   - Validate YAML syntax around line 1122
   - Fix indentation issues
   - Validate against OpenAPI 3.0.3 schema
   - Test Swagger UI loads without errors

2. **Auth Refresh Fix**:
   - Add `CheckAuth()` call at start of all library API methods
   - Verify refresh token persistence after refresh
   - Add comprehensive error handling
   - Add integration tests for token refresh flow

3. **Testing**:
   - Unit tests for token refresh logic
   - Integration tests for 25+ minute token lifecycle
   - YAML validation in CI/CD

