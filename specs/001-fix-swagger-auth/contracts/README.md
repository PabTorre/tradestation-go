# API Contracts: Fix Swagger Parser Error and Auth Token Refresh

**Feature**: 001-fix-swagger-auth  
**Date**: 2025-01-27

## Overview

This feature fixes bugs in existing functionality rather than adding new endpoints. The contracts here document the expected behavior of existing endpoints after the fixes.

## Existing Endpoints (No Changes)

### GET /api/v1/auth/status

**Purpose**: Returns current authentication status, including token expiration times.

**Expected Behavior After Fix**:
- Automatically refreshes access token if it expires within 1 minute
- Returns accurate `access_token_expires_at` timestamp
- Returns accurate `access_token_seconds_remaining` countdown
- Returns `refresh_token_present: true` when refresh token is available
- Returns `access_token_valid: true` when token is valid and refreshed

**Response Schema** (unchanged):
```json
{
  "access_token_expires_at": "2025-01-27T15:30:00Z",
  "access_token_valid": true,
  "access_token_seconds_remaining": 1200,
  "access_token_last_update": "2025-01-27T15:10:00Z",
  "refresh_token_present": true,
  "refresh_token_last_update": "2025-01-27T14:00:00Z",
  "refresh_token_expires_at": null,
  "authorization_url": "",
  "requires_interaction": false
}
```

### GET /api/

**Purpose**: Serves Swagger UI for API documentation.

**Expected Behavior After Fix**:
- Loads without parser errors
- Displays all API endpoints
- All schema definitions visible and expandable
- No YAML parsing errors in browser console

**Response**: HTML page with embedded Swagger UI

### GET /api/openapi.yaml

**Purpose**: Serves the OpenAPI specification file.

**Expected Behavior After Fix**:
- Returns valid YAML (no parser errors)
- Valid OpenAPI 3.0.3 schema
- All endpoints and schemas included
- Proper Content-Type: `application/yaml`

**Response**: Valid YAML file

## Internal API Contracts

### library/auth.go - CheckAuth()

**Contract**: Ensures access token is valid before API operations.

**Pre-conditions**:
- `api.token` may be nil or contain expired token
- Refresh token may be available in `api.token.RefreshToken` or viper config

**Post-conditions**:
- `api.token.AccessToken` is valid and not expired (or will not expire within 1 minute)
- `api.client` has Bearer token set
- If refresh was needed and succeeded, tokens are persisted to state file

**Behavior**:
1. Load token from state file if needed
2. Load refresh token from viper if needed
3. Parse access token JWT
4. If expired or expires within 1 minute:
   - If refresh token available: call `refreshAuth()`
   - If refresh fails: call `authenticate()`
5. Update HTTP client with new token

### library/auth.go - refreshAuth()

**Contract**: Refreshes access token using refresh token.

**Pre-conditions**:
- `api.token.RefreshToken` is valid and not expired
- OAuth provider is accessible

**Post-conditions** (on success):
- `api.token.AccessToken` contains new access token
- `api.token.RefreshToken` updated if new refresh token provided
- `api.client` has new Bearer token set
- State file updated with new tokens
- Viper config updated with new refresh token

**Post-conditions** (on failure):
- `api.token` set to nil
- `api.client` auth cleared
- State file deleted if refresh token invalid
- Viper refresh token cleared

**Error Handling**:
- Network errors: Return error, clear token state
- Invalid refresh token (4xx): Clear tokens, delete state file
- Server errors (5xx): Return error, preserve token state for retry

## Testing Contracts

### Unit Test Contracts

**Test: Token Refresh Before Expiration**
- Given: Access token expires in 30 seconds, refresh token available
- When: CheckAuth() called
- Then: refreshAuth() called, new token obtained, persisted

**Test: Token Refresh After Expiration**
- Given: Access token expired, refresh token available
- When: CheckAuth() called
- Then: refreshAuth() called, new token obtained, persisted

**Test: Refresh Token Invalid**
- Given: Access token expired, invalid refresh token
- When: CheckAuth() called
- Then: authenticate() called, full OAuth flow initiated

### Integration Test Contracts

**Test: 25-Minute Token Lifecycle**
- Given: Initial authentication with refresh token
- When: Wait 25 minutes, make API calls every 5 minutes
- Then: All API calls succeed, token refreshed automatically, no user interaction required

**Test: Swagger UI Load**
- Given: Fixed OpenAPI YAML file
- When: Access /api/ in browser
- Then: Swagger UI loads, all endpoints visible, no parser errors

