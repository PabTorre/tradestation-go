# API Contracts: Authentication Error with Login URL

**Feature**: 001-auth-error-url  
**Date**: 2026-01-13

## Contract Files

### `authentication-error-response.yaml`

OpenAPI 3.0.3 schema documenting the authentication error response format.

**Key Points**:
- HTTP Status: `401 Unauthorized`
- Content-Type: `application/json`
- Required fields: `error`, `error_description`, `auth_url`
- `auth_url` contains the OAuth2 authorization URL for client redirection

## Usage

This contract documents the error response format that all protected API endpoints will return when authentication is required but not available.

**Protected Endpoints** (may return 401 with auth_url):
- `GET /api/v1/accounts`
- `GET /api/v1/accounts/{id}/balances`
- `GET /api/v1/accounts/{id}/positions`
- `GET /api/v1/accounts/{id}/orders`
- `POST /api/v1/orders`
- `GET /api/v1/quotes/{symbol}`
- All other endpoints that call TradeStation API

**Unprotected Endpoints** (never return 401 with auth_url):
- `GET /health`
- `GET /api/v1/health`
- `GET /api/v1/status`
- `GET /api/v1/auth/status`
- `POST /api/v1/auth`
- `GET /auth/callback`

## Client Integration

Clients should:
1. Check for HTTP 401 status code
2. Parse JSON response body
3. Extract `auth_url` field
4. Redirect user to authorization URL
5. After callback completes, retry original request

## Example Response

```json
{
  "error": "authentication_required",
  "error_description": "Authentication is required to access this resource",
  "auth_url": "https://signin.tradestation.com/authorize?response_type=code&client_id=CLIENT_ID&redirect_uri=http://localhost:3000&state=STATE&scope=openid%20profile%20MarketData%20ReadAccount%20Trade&audience=https://api.tradestation.com"
}
```
