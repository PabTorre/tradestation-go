# Data Model: Fix Swagger Parser Error and Auth Token Refresh

**Feature**: 001-fix-swagger-auth  
**Date**: 2025-01-27

## Entities

### OpenAPI Specification

**Purpose**: Defines the API structure, endpoints, schemas, and examples for Swagger UI documentation.

**Attributes**:
- File path: `server/openapi.yaml`
- Format: YAML (OpenAPI 3.0.3)
- Structure: Hierarchical YAML with consistent 2-space indentation
- Sections: `openapi`, `info`, `servers`, `paths`, `components/schemas`

**Validation Rules**:
- MUST be valid YAML syntax (no parser errors)
- MUST conform to OpenAPI 3.0.3 schema
- MUST use consistent 2-space indentation (no tabs)
- MUST have valid YAML structure for all mapping entries

**State Transitions**:
- Invalid YAML → Valid YAML (fix indentation/syntax)
- Valid YAML → Validated OpenAPI (schema validation)

### Access Token

**Purpose**: Short-lived OAuth2 credential for API authorization (expires ~20 minutes).

**Attributes**:
- `AccessToken`: JWT string containing authorization claims
- `ExpiresIn`: Duration in seconds until expiration
- `Expiration`: Calculated expiration time (issued_at + expires_in)
- `IDToken`: Optional identity token

**Validation Rules**:
- MUST be valid JWT format
- MUST be refreshed before expiration (within 1 minute of expiration)
- MUST be persisted to state file after refresh
- MUST be set in HTTP client after refresh

**State Transitions**:
- Valid → Near expiration (within 1 minute) → Refreshed → Valid
- Valid → Expired → Refresh attempted → Valid (if refresh succeeds) or Requires re-auth (if refresh fails)

**Relationships**:
- Belongs to OAuthToken (contains access token + refresh token)
- Used by HTTP client for Bearer authentication

### Refresh Token

**Purpose**: Long-lived OAuth2 credential for obtaining new access tokens without user interaction.

**Attributes**:
- `RefreshToken`: String token value
- `ObtainedAt`: Timestamp when refresh token was received
- `LastUpdate`: Timestamp when refresh token was last updated

**Validation Rules**:
- MUST be present for automatic token refresh
- MUST be persisted to both state file and viper config
- MUST be updated when new refresh token is received from OAuth provider
- MUST NOT be "EOF" (special marker for invalid token)

**State Transitions**:
- Valid → Used for refresh → Valid (if refresh succeeds) or Invalid (if refresh fails)
- Valid → Expired → Requires re-authentication

**Relationships**:
- Belongs to OAuthToken (contains access token + refresh token)
- Used by `refreshAuth()` to obtain new access tokens

### Token State

**Purpose**: Persistent storage of authentication tokens that survives application restarts.

**Attributes**:
- `StateFile`: Encrypted file path (from viper config `state_file`)
- `EncryptedData`: AES-encrypted JSON containing OAuthToken
- `ViperConfig`: In-memory config storage for refresh token

**Validation Rules**:
- MUST be encrypted before writing to disk
- MUST be decrypted when loading from disk
- MUST contain valid JSON structure
- MUST be updated atomically (both state file and viper)

**State Transitions**:
- Empty → Initialized (after first authentication)
- Initialized → Updated (after token refresh)
- Updated → Loaded (on application restart)

**Relationships**:
- Contains OAuthToken (access token + refresh token)
- Persisted to disk and viper config

### OAuthToken

**Purpose**: Container for both access and refresh tokens with metadata.

**Attributes**:
- `AccessToken`: JWT access token
- `RefreshToken`: Refresh token string
- `ExpiresIn`: Access token expiration duration
- `IDToken`: Optional identity token

**Validation Rules**:
- MUST have AccessToken for API calls
- MUST have RefreshToken for automatic refresh
- MUST be serializable to JSON for state file
- MUST be updated atomically (both tokens together)

**State Transitions**:
- Empty → Authenticated (after OAuth flow)
- Authenticated → Refreshed (after refreshAuth())
- Refreshed → Persisted (written to state file)

**Relationships**:
- Contains AccessToken and RefreshToken
- Stored in TokenState (encrypted state file)

## Data Flow

### Token Refresh Flow

```
1. API call initiated
2. CheckAuth() called
3. Parse access token JWT
4. Check expiration (within 1 minute?)
5. If near expiration:
   a. Call refreshAuth() with refresh token
   b. Receive new access token + optional new refresh token
   c. Update api.token
   d. Update HTTP client Bearer token
   e. Persist to state file (writeStateFile())
   f. Update viper config (if new refresh token)
6. Proceed with API call
```

### State Persistence Flow

```
1. Token refresh succeeds
2. Update api.token (in-memory)
3. Encrypt token JSON
4. Write to state file (atomic write)
5. Update viper config (in-memory)
6. Log success
```

## Validation Requirements

### OpenAPI YAML Validation

- YAML syntax validation (no parser errors)
- OpenAPI 3.0.3 schema validation
- Indentation consistency (2 spaces, no tabs)
- String escaping for special characters

### Token Validation

- JWT format validation
- Expiration time calculation
- Refresh token presence check
- State file integrity (encryption/decryption)

## Error Scenarios

### Token Refresh Failures

- Network error during refresh → Fall back to authenticate()
- Invalid refresh token → Clear tokens, require re-auth
- Refresh token expired → Clear tokens, require re-auth
- State file write failure → Log error, continue with in-memory token

### YAML Parsing Failures

- Invalid indentation → Fix indentation, re-validate
- Invalid YAML syntax → Fix syntax error, re-validate
- OpenAPI schema violation → Fix schema, re-validate

