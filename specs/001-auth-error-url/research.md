# Research: Authentication Error with Login URL

**Feature**: 001-auth-error-url  
**Date**: 2026-01-13  
**Phase**: 0 - Outline & Research

## Research Questions

### 1. Authentication Error Detection and URL Generation

**Question**: How should the library detect when authentication is required and generate the authorization URL without breaking existing flows?

**Research Findings**:
- Current flow: `CheckAuth()` calls `authenticate()` when no tokens exist, which generates the URL and stores it in `api.lastAuthURL`
- `LastAuthURL()` method already exists to retrieve the URL
- `CurrentAuthStatus()` already includes `AuthorizationURL` field when available
- Issue: `CheckAuth()` doesn't return an error when authentication is required - it just generates the URL and continues

**Decision**: Create a new method `RequiresAuthentication()` that:
- Checks if valid tokens exist
- If not, generates the authorization URL (via existing `authenticate()` logic)
- Returns a structured error type `AuthenticationRequiredError` that includes the authorization URL
- This error can be checked by library methods before making API calls
- Server layer catches this error type and formats as HTTP 401

**Rationale**: 
- Maintains backward compatibility (existing `CheckAuth()` behavior unchanged)
- Provides explicit error type for server layer to handle
- Reuses existing URL generation infrastructure
- Follows Go error handling best practices

**Alternatives Considered**:
- Modify `CheckAuth()` to return error: Rejected - breaks existing code that relies on void return
- Add boolean return to `CheckAuth()`: Rejected - less explicit than error type, harder to extend
- Check in every library method: Rejected - too much duplication, violates DRY principle

---

### 2. Error Response Format for REST APIs

**Question**: What is the standard format for OAuth2 authentication errors in REST API responses?

**Research Findings**:
- RFC 6750 (OAuth2 Bearer Token Usage) specifies `WWW-Authenticate` header for 401 responses
- Common practice: Include error details in JSON body for programmatic clients
- Standard fields: `error` (error code), `error_description` (human-readable), `error_uri` (optional)
- For OAuth2 authorization flows, including `authorization_url` is a common extension

**Decision**: Use JSON error response format:
```json
{
  "error": "authentication_required",
  "error_description": "Authentication is required to access this resource",
  "auth_url": "https://signin.tradestation.com/authorize?..."
}
```

HTTP Status: `401 Unauthorized`  
Content-Type: `application/json`

**Rationale**:
- Follows OAuth2 error response conventions
- Includes both standard fields (`error`, `error_description`) and custom field (`auth_url`)
- Machine-readable for client automation
- Human-readable for debugging

**Alternatives Considered**:
- Only `WWW-Authenticate` header: Rejected - less useful for programmatic clients, harder to parse
- Custom format without standard fields: Rejected - doesn't follow industry conventions
- Separate endpoint for auth URL: Rejected - adds complexity, requires extra round-trip

---

### 3. Integration Point: Library to Server Error Handling

**Question**: How should the server layer detect and handle authentication errors from the library?

**Research Findings**:
- Go best practice: Use error types/interfaces for error classification
- Current server handlers catch generic errors and return 500
- Need to distinguish authentication errors from other errors
- Server should check authentication before calling library methods, or catch specific error type

**Decision**: 
1. Create `AuthenticationRequiredError` type in library package:
   ```go
   type AuthenticationRequiredError struct {
       AuthorizationURL string
       Message          string
   }
   ```
2. Library methods check authentication before API calls, return `AuthenticationRequiredError` if required
3. Server handlers use `errors.Is()` or type assertion to detect this error
4. Server formats as HTTP 401 with JSON body containing `auth_url`

**Rationale**:
- Follows Go error handling idioms
- Type-safe error detection
- Clear separation of concerns (library detects, server formats)
- Minimal changes to existing code

**Alternatives Considered**:
- Server checks auth status before every call: Rejected - adds latency, duplicates logic
- Global error handler middleware: Rejected - overkill for single error type, adds complexity
- Return auth status with every response: Rejected - unnecessary overhead, not RESTful

---

### 4. Concurrent Authentication Requests

**Question**: How should the system handle multiple concurrent requests that all require authentication?

**Research Findings**:
- Current `authenticate()` generates a new state/URL each time
- Multiple clients could get different auth URLs
- OAuth2 state parameter ensures security (prevents CSRF)
- Callback endpoint already handles state validation

**Decision**: 
- Each authentication check generates a unique authorization URL with unique state parameter
- Multiple concurrent requests will receive different `auth_url` values (each with unique state)
- This is acceptable and secure - each client authenticates independently
- After authentication, all clients can use the same refresh token (if configured)

**Rationale**:
- OAuth2 state parameter provides security (CSRF protection)
- Independent authentication flows prevent conflicts
- Refresh token sharing (if configured) allows authenticated state to benefit all clients
- Matches existing OAuth2 callback handling

**Alternatives Considered**:
- Single shared auth URL: Rejected - security risk (state collision), violates OAuth2 best practices
- Queue authentication requests: Rejected - adds complexity, delays responses unnecessarily
- Reject concurrent auth requests: Rejected - poor user experience, not scalable

---

### 5. Endpoint Authentication Requirements

**Question**: How to determine which endpoints require authentication vs which don't?

**Research Findings**:
- Current code: All library methods call `CheckAuth()` before API calls
- Health check endpoints (`/health`, `/status`) don't require authentication
- Auth endpoints (`/auth`, `/auth/callback`) don't require authentication
- All other API endpoints require authentication (accounts, orders, positions, quotes)

**Decision**:
- Library methods that call TradeStation API automatically require authentication (they call `CheckAuth()`)
- Server endpoints that don't call library methods don't require authentication
- Server middleware or per-handler checks can determine if endpoint requires auth
- Error response with `auth_url` only returned for endpoints that require authentication

**Rationale**:
- Matches current architecture (library methods handle auth)
- Clear separation: library = authenticated, server = decides based on endpoint
- No changes needed to library method signatures
- Server has full control over which endpoints return auth errors

**Alternatives Considered**:
- Explicit authentication requirement flag on library methods: Rejected - adds complexity, breaks existing code
- Server-level authentication middleware: Rejected - overkill, current per-handler approach is sufficient
- Configuration file for endpoint auth requirements: Rejected - adds maintenance burden, code is clearer

---

## Summary

All research questions resolved. Key decisions:
1. Create `AuthenticationRequiredError` type with authorization URL
2. Use standard OAuth2 error response format with `auth_url` extension
3. Server detects error type and formats as HTTP 401
4. Each authentication check generates unique URL (secure, concurrent-safe)
5. Library methods inherently require auth; server determines endpoint requirements

No blocking clarifications remain. Ready for Phase 1 design.
