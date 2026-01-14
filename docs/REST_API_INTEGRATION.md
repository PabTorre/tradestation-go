# REST API Integration Guide

## Overview

The TradeStation Go REST API provides HTTP endpoints for interacting with TradeStation trading functionality. This API enables any third-party system to integrate with TradeStation trading capabilities via standard HTTP requests.

### What This API Provides

- **Authentication**: OAuth2 authentication endpoints for TradeStation authorization
- **Order Management**: Place single orders, bracket orders, and OCO (One-Cancels-Other) orders
- **Account Information**: Retrieve account balances, positions, and order history
- **Market Data**: Real-time quotes and historical bar data
- **RESTful Design**: Standard HTTP methods (GET, POST, DELETE) with JSON request/response formats

### When to Use REST API Integration vs Library

**Use the REST API** when:
- You're building a non-Go application (Python, JavaScript, Java, C#, etc.)
- You need language-agnostic integration
- You want to interact with the service via HTTP
- You're building microservices or distributed systems
- You need to integrate from multiple programming languages
- You want to use standard HTTP tools (curl, Postman, etc.)

**Use the Library Integration** (see [Library Integration Guide](./LIBRARY_INTEGRATION.md)) when:
- You're building a Go application
- You need direct programmatic control with type-safe interfaces
- You want compile-time error checking
- You want to leverage Go's concurrency features

## Prerequisites

Before integrating with the TradeStation Go REST API, ensure you have:

### HTTP Client Capabilities

- Ability to make HTTP/HTTPS requests (GET, POST, DELETE)
- Support for JSON request/response bodies
- Support for OAuth2 redirect flows (for authentication)
- Ability to handle HTTP status codes and error responses

### TradeStation API Credentials

You need the following credentials from TradeStation:

1. **API Key** (Client ID) - Your TradeStation application's OAuth2 client ID
2. **Secret** (Client Secret) - Your TradeStation application's OAuth2 client secret
3. **Account ID** - Your TradeStation account identifier

### API Base URL

The API base URL depends on your deployment:
- **Local Development**: `http://localhost:3000`
- **API v1 Endpoints**: `http://localhost:3000/api/v1` (or your deployed base URL)

### Service Configuration

The TradeStation Go service must be configured with:
- `TRADESTATION_API_KEY` - TradeStation OAuth2 client ID
- `TRADESTATION_SECRET` - TradeStation OAuth2 client secret
- `TRADING_ENVIRONMENT` - `SIM` for simulation, `LIVE` for production

See the service documentation for complete configuration details.

## Quick Start

### 1. Check Service Health

Verify the service is running:

```bash
curl http://localhost:3000/health
```

Response:
```json
{
  "status": "healthy",
  "service": "tradestation-go"
}
```

### 2. Check Authentication Status

Check if authentication is required:

```bash
curl http://localhost:3000/api/v1/auth/status
```

Response:
```json
{
  "access_token_valid": false,
  "requires_interaction": true,
  "authorization_url": "https://signin.tradestation.com/authorize?..."
}
```

### 3. Authenticate

If authentication is required, initiate the OAuth2 flow:

```bash
curl -X POST http://localhost:3000/api/v1/auth \
  -H "Content-Type: application/json" \
  -d '{"no_browser": true}'
```

This returns an `authorization_url`. Redirect the user to this URL to complete authentication.

### 4. Get Accounts

After authentication, retrieve accounts:

```bash
curl http://localhost:3000/api/v1/accounts
```

Response:
```json
[
  {
    "AccountID": "SIM1234567M",
    "AccountType": "Margin",
    "BuyingPower": 100000.00,
    "CashBalance": 50000.00,
    "AccountValue": 50000.00
  }
]
```

### 5. Get Positions

Get positions for an account:

```bash
curl "http://localhost:3000/api/v1/accounts/SIM1234567M/positions"
```

## API Overview

### Base URL

- **API v1**: `http://localhost:3000/api/v1` (or your deployed base URL)
- **Health Check**: `http://localhost:3000/health`

### API Versioning

The API uses URL-based versioning:
- `/api/v1/` - Current API version
- Future versions will use `/api/v2/`, etc.

### OpenAPI Specification

The complete API specification is available in OpenAPI 3.0.3 format:

- **OpenAPI Spec**: `http://localhost:3000/api/openapi.yaml`
- **Swagger UI**: `http://localhost:3000/api/`

The Swagger UI provides an interactive API explorer where you can:
- Browse all available endpoints
- View request/response schemas
- Test API calls directly from the browser

### Content Type

All requests and responses use JSON:
- **Content-Type**: `application/json`
- **Accept**: `application/json`

## Authentication

The TradeStation Go REST API uses OAuth2 authentication with TradeStation. Authentication is required for most endpoints.

### Authentication Endpoints

#### Get Authentication Status

Check current authentication status:

```http
GET /api/v1/auth/status
```

**Response (200 OK)**:
```json
{
  "access_token_valid": true,
  "access_token_expires_at": "2024-01-15T10:30:00Z",
  "access_token_seconds_remaining": 3600,
  "refresh_token_present": true,
  "requires_interaction": false
}
```

If `requires_interaction` is `true`, you need to complete the OAuth2 flow.

#### Initiate Authentication

Start the OAuth2 authorization flow:

```http
POST /api/v1/auth
Content-Type: application/json

{
  "force": false,
  "no_browser": true,
  "callback_port": "3000"
}
```

**Request Parameters**:
- `force` (boolean, optional): Force re-authorization even if tokens are valid (default: `false`)
- `no_browser` (boolean, optional): Don't open browser automatically (default: `false`)
- `callback_port` (string, optional): OAuth2 callback port (default: `"3000"`)

**Response (200 OK)**:
```json
{
  "access_token_valid": false,
  "requires_interaction": true,
  "authorization_url": "https://signin.tradestation.com/authorize?response_type=code&client_id=...&redirect_uri=...&state=...&scope=..."
}
```

### OAuth2 Flow

1. **Client calls** `POST /api/v1/auth` to initiate authentication
2. **Service returns** `authorization_url` in the response
3. **Client redirects user** to `authorization_url` (or opens in browser)
4. **User completes** TradeStation authentication
5. **TradeStation redirects** to callback URL (handled by service)
6. **Service exchanges** authorization code for tokens
7. **Client can now** make authenticated API calls

### Authentication Errors

If authentication is required but not available, endpoints return HTTP 401 with:

```json
{
  "error": "authentication_required",
  "error_description": "Authentication is required to access this resource",
  "auth_url": "https://signin.tradestation.com/authorize?..."
}
```

Handle this by:
1. Extracting `auth_url` from the error response
2. Redirecting user to `auth_url`
3. After user completes authentication, retry the original request

## Request/Response Formats

### Request Format

All requests use JSON format:

**Headers**:
```
Content-Type: application/json
Accept: application/json
```

**Example Request Body**:
```json
{
  "AccountID": "SIM12345678M",
  "Symbol": "AAPL",
  "Quantity": "100",
  "OrderType": "Limit",
  "TradeAction": "BUY",
  "LimitPrice": "150.00",
  "TimeInForce": {
    "Duration": "DAY"
  }
}
```

### Response Format

All successful responses return JSON:

**Success Response (200 OK)**:
```json
{
  "OrderID": "12345678",
  "Status": "OPN",
  "Symbol": "AAPL",
  "Quantity": 100
}
```

### Error Format

Error responses use standard HTTP status codes with JSON error details:

**Error Response (400 Bad Request)**:
```json
{
  "error": "Invalid request: AccountID required"
}
```

**Error Response (401 Unauthorized)**:
```json
{
  "error": "authentication_required",
  "error_description": "Authentication is required to access this resource",
  "auth_url": "https://signin.tradestation.com/authorize?..."
}
```

**Error Response (404 Not Found)**:
```json
{
  "error": "Account not found"
}
```

**Error Response (500 Internal Server Error)**:
```json
{
  "error": "Internal server error: failed to retrieve accounts"
}
```

## Core Operations

### Account Operations

#### List All Accounts

Retrieve all TradeStation accounts:

```http
GET /api/v1/accounts
```

**Response (200 OK)**:
```json
[
  {
    "AccountID": "SIM12345678M",
    "AccountType": "Margin",
    "BuyingPower": 100000.00,
    "CashBalance": 50000.00,
    "AccountValue": 50000.00
  }
]
```

#### Get Account Balances

Get balances for a specific account:

```http
GET /api/v1/accounts/{accountId}/balances
```

**Path Parameters**:
- `accountId` (string, required): TradeStation account ID

**Response (200 OK)**:
```json
{
  "AccountID": "SIM12345678M",
  "BuyingPower": 100000.00,
  "CashBalance": 50000.00,
  "Equity": 50000.00,
  "MarketValue": 0.00,
  "UnrealizedPnL": 0.00
}
```

### Position Queries

#### Get All Positions

Get all positions for an account:

```http
GET /api/v1/accounts/{accountId}/positions
```

**Path Parameters**:
- `accountId` (string, required): TradeStation account ID

**Response (200 OK)**:
```json
[
  {
    "Symbol": "AAPL",
    "Quantity": 100,
    "AveragePrice": 150.00,
    "CurrentPrice": 155.00
  }
]
```

#### Get Position for Symbol

Get position for a specific symbol:

```http
GET /api/v1/accounts/{accountId}/positions/{symbol}
```

**Path Parameters**:
- `accountId` (string, required): TradeStation account ID
- `symbol` (string, required): Trading symbol (e.g., "AAPL")

**Response (200 OK)**:
```json
{
  "Symbol": "AAPL",
  "Quantity": 100,
  "AveragePrice": 150.00,
  "CurrentPrice": 155.00
}
```

**Response (404 Not Found)** if position doesn't exist.

### Order Placement

#### Place Single Order

Place a single order:

```http
POST /api/v1/orders
Content-Type: application/json

{
  "AccountID": "SIM12345678M",
  "Symbol": "AAPL",
  "Quantity": "100",
  "OrderType": "Limit",
  "TradeAction": "BUY",
  "LimitPrice": "150.00",
  "TimeInForce": {
    "Duration": "DAY"
  }
}
```

**Request Body Fields**:
- `AccountID` (string, required): TradeStation account ID
- `Symbol` (string, required): Trading symbol
- `Quantity` (string, required): Order quantity (string format per TradeStation API)
- `OrderType` (string, required): `Market`, `Limit`, `StopMarket`, `StopLimit`
- `TradeAction` (string, required): `BUY`, `SELL`, `BUYTOCOVER`, `SELLSHORT`
- `LimitPrice` (string, optional): Limit price (required for Limit/StopLimit orders)
- `StopPrice` (string, optional): Stop price (required for StopMarket/StopLimit orders)
- `TimeInForce.Duration` (string, required): `DAY`, `GTC`, `IOC`, `FOK`, etc.

**Response (200 OK)**:
```json
{
  "OrderID": "12345678",
  "Status": "OPN",
  "Symbol": "AAPL",
  "Quantity": 100,
  "OrderType": "Limit",
  "TradeAction": "BUY"
}
```

#### Place Bracket Order

Place a bracket order (entry order with stop-loss and optional take-profit):

```http
POST /api/v1/orders/bracket
Content-Type: application/json

{
  "AccountID": "SIM12345678M",
  "Symbol": "AAPL",
  "Quantity": "100",
  "EntryPrice": "150.00",
  "StopPrice": "145.00",
  "TargetPrice": "160.00"
}
```

**Response (200 OK)**:
```json
{
  "orders": [
    {
      "OrderID": "12345678",
      "Status": "OPN",
      "Symbol": "AAPL"
    }
  ],
  "count": 1
}
```

#### Place OCO Order

Place an OCO (One-Cancels-Other) order:

```http
POST /api/v1/orders/oco
Content-Type: application/json

{
  "AccountID": "SIM12345678M",
  "Orders": [
    {
      "Symbol": "AAPL",
      "Quantity": "100",
      "OrderType": "Limit",
      "TradeAction": "BUY",
      "LimitPrice": "150.00",
      "TimeInForce": {"Duration": "DAY"}
    },
    {
      "Symbol": "AAPL",
      "Quantity": "100",
      "OrderType": "Limit",
      "TradeAction": "BUY",
      "LimitPrice": "151.00",
      "TimeInForce": {"Duration": "DAY"}
    }
  ]
}
```

#### Cancel Order

Cancel an order:

```http
DELETE /api/v1/orders/{orderId}
```

**Path Parameters**:
- `orderId` (string, required): Order ID to cancel

**Response (200 OK or 204 No Content)**:
Order cancelled successfully.

#### Get Orders

Get all orders for an account:

```http
GET /api/v1/accounts/{accountId}/orders?status=OPN
```

**Query Parameters**:
- `status` (string, optional): Filter by status (`OPN`, `FLL`, `CAN`, etc.)

**Response (200 OK)**:
```json
[
  {
    "OrderID": "12345678",
    "Status": "OPN",
    "Symbol": "AAPL",
    "Quantity": 100,
    "OrderType": "Limit",
    "TradeAction": "BUY"
  }
]
```

### Market Data

#### Get Quote

Get current quote for a symbol:

```http
GET /api/v1/quotes/{symbol}
```

**Path Parameters**:
- `symbol` (string, required): Trading symbol

**Response (200 OK)**:
```json
{
  "Symbol": "AAPL",
  "Bid": 154.50,
  "Ask": 154.60,
  "Last": 154.55,
  "Volume": 1000000,
  "High": 155.00,
  "Low": 153.00
}
```

#### Get Historical Bars

Get historical bar data:

```http
GET /api/v1/bars?symbol=AAPL&interval=5&unit=Minute&barsback=100
```

**Query Parameters**:
- `symbol` (string, required): Trading symbol
- `interval` (string, required): Bar interval (e.g., `"5"` for 5-minute bars)
- `unit` (string, required): `Minute`, `Daily`, etc.
- `barsback` (integer, optional): Number of bars to retrieve
- `startdate` (string, optional): Start date (format: `YYYY-MM-DD`)
- `enddate` (string, optional): End date (format: `YYYY-MM-DD`)

**Response (200 OK)**:
```json
{
  "Bars": [
    {
      "Symbol": "AAPL",
      "Open": 150.00,
      "High": 151.00,
      "Low": 149.50,
      "Close": 150.75,
      "Volume": 1000000,
      "Time": "2024-01-15T09:30:00Z"
    }
  ]
}
```

## Error Handling

### HTTP Status Codes

The API uses standard HTTP status codes:

- **200 OK**: Request successful
- **204 No Content**: Request successful, no content returned
- **400 Bad Request**: Invalid request (missing parameters, invalid format, etc.)
- **401 Unauthorized**: Authentication required (see [Authentication](#authentication) section)
- **404 Not Found**: Resource not found (account, order, position, etc.)
- **500 Internal Server Error**: Server error (API errors, network issues, etc.)

### Authentication Errors (401)

When authentication is required:

```json
{
  "error": "authentication_required",
  "error_description": "Authentication is required to access this resource",
  "auth_url": "https://signin.tradestation.com/authorize?..."
}
```

**Handling**:
1. Extract `auth_url` from response
2. Redirect user to `auth_url` for authentication
3. After authentication completes, retry the original request

### Client Errors (400)

Invalid request format or parameters:

```json
{
  "error": "Invalid request: AccountID required"
}
```

**Common Causes**:
- Missing required parameters
- Invalid parameter format
- Invalid symbol or account ID
- Invalid order parameters (e.g., missing LimitPrice for Limit order)

### Server Errors (500)

Internal server errors:

```json
{
  "error": "Internal server error: failed to retrieve accounts"
}
```

**Common Causes**:
- TradeStation API errors
- Network connectivity issues
- Service configuration issues

### Error Handling Best Practices

1. **Always check HTTP status codes** before processing response body
2. **Handle 401 errors** by initiating authentication flow
3. **Validate request parameters** before sending requests
4. **Implement retry logic** for transient errors (network issues, temporary API errors)
5. **Log error details** for debugging
6. **Display user-friendly error messages** based on error types

## Rate Limiting

The TradeStation Go REST API service internally manages rate limiting to respect TradeStation API limits. The service does not expose explicit rate limit headers, but implements internal throttling.

### TradeStation API Rate Limits

TradeStation API has rate limits for different endpoint types:
- **Accounts**: Relatively low frequency (accounts don't change often)
- **Orders**: Moderate frequency (order status can change frequently)
- **Positions**: Moderate frequency (positions change when orders execute)
- **Quotes**: Higher frequency (market data can be requested more often)

### Service Behavior

The service implements internal rate limiting to:
- Prevent exceeding TradeStation API rate limits
- Avoid receiving 429 (Too Many Requests) errors
- Ensure reliable API interactions

### Best Practices

1. **Don't poll excessively**: Use reasonable polling intervals (e.g., 5-10 seconds for orders, 1-2 seconds for quotes)
2. **Batch requests when possible**: Use batch endpoints when available
3. **Cache responses**: Cache account information and positions when appropriate
4. **Handle 429 errors**: If you receive 429 errors, implement exponential backoff
5. **Use WebSockets/streaming**: For real-time data, consider using streaming endpoints if available

## Troubleshooting

### Common Issues

#### "authentication_required" Error (401)

**Symptom**: Receiving 401 responses with `authentication_required` error.

**Solutions**:
1. Check authentication status: `GET /api/v1/auth/status`
2. If `requires_interaction` is `true`, initiate authentication: `POST /api/v1/auth`
3. Redirect user to `auth_url` from error response
4. Wait for user to complete OAuth2 flow
5. Retry the original request

#### "Account not found" Error (404)

**Symptom**: Getting 404 when accessing account endpoints.

**Solutions**:
1. Verify account ID is correct
2. List all accounts: `GET /api/v1/accounts` to see available accounts
3. Ensure account ID matches an account associated with your credentials

#### "Invalid request" Error (400)

**Symptom**: Receiving 400 Bad Request errors.

**Solutions**:
1. Check request format (must be valid JSON)
2. Verify all required parameters are present
3. Check parameter formats (e.g., Quantity as string, dates as YYYY-MM-DD)
4. Review OpenAPI spec for exact parameter requirements

#### Connection Errors

**Symptom**: Unable to connect to API, timeouts, or network errors.

**Solutions**:
1. Verify service is running: `GET /health`
2. Check base URL is correct
3. Verify network connectivity
4. Check firewall/security group settings
5. Ensure service is accessible from your network

#### Service Errors (500)

**Symptom**: Receiving 500 Internal Server Error responses.

**Solutions**:
1. Check service logs for detailed error messages
2. Verify service configuration (credentials, environment variables)
3. Check TradeStation API status
4. Verify TradeStation API credentials are valid
5. Check network connectivity to TradeStation API

### Debugging Tips

1. **Use Swagger UI**: Test API calls interactively at `http://localhost:3000/api/`
2. **Check Health Endpoint**: Verify service is running: `GET /health`
3. **Check Auth Status**: Verify authentication state: `GET /api/v1/auth/status`
4. **Review OpenAPI Spec**: Check exact request/response formats: `GET /api/openapi.yaml`
5. **Enable Verbose Logging**: Check service logs for detailed error information
6. **Test with curl**: Use curl to test API calls and see raw HTTP responses

### Getting Help

1. **OpenAPI Specification**: Review `http://localhost:3000/api/openapi.yaml` for complete API schema
2. **Swagger UI**: Use `http://localhost:3000/api/` for interactive API exploration
3. **Library Documentation**: See [Library Integration Guide](./LIBRARY_INTEGRATION.md) for implementation details
4. **Service Logs**: Check service logs for detailed error messages
5. **TradeStation API Documentation**: Refer to TradeStation's official API documentation

## Security Best Practices

### Credential Storage

1. **Never expose credentials**: API credentials should be stored securely on the server side
2. **Use environment variables**: Store credentials in environment variables, not in code
3. **Secure configuration files**: If using config files, ensure proper file permissions
4. **Avoid hardcoding**: Never hardcode credentials in client applications
5. **Use secret management**: For production, use secret management systems (HashiCorp Vault, AWS Secrets Manager, etc.)

### Token Management

1. **Don't expose tokens**: Access tokens should never be exposed to client applications
2. **Server-side authentication**: Handle OAuth2 flow on the server side
3. **Token storage**: Store tokens securely on the server (encrypted at rest)
4. **Token expiration**: The service handles token refresh automatically
5. **Refresh token security**: Refresh tokens provide long-term access; protect them carefully

### Secure Connections

1. **Use HTTPS**: Always use HTTPS in production (never HTTP)
2. **Certificate validation**: Ensure SSL certificates are validated
3. **TLS version**: Use modern TLS versions (TLS 1.2 or higher)
4. **Network security**: Run service in secure network environment

### Environment Separation

1. **SIM vs LIVE**: Always use SIM environment for development/testing
2. **Separate credentials**: Use different credentials for SIM and LIVE environments
3. **Environment-specific URLs**: Use environment-specific base URLs
4. **Testing**: Thoroughly test in SIM environment before using LIVE

### API Security

1. **Authentication**: Always authenticate before making API calls
2. **Authorization**: Verify users can only access their own accounts/data
3. **Input validation**: Validate all inputs on the client side before sending requests
4. **Error messages**: Don't expose sensitive information in error messages
5. **Rate limiting**: Respect rate limits and implement appropriate throttling
6. **Audit logging**: Log all API operations for audit purposes

### Client Application Security

1. **HTTPS only**: Use HTTPS for all API communications
2. **Secure storage**: Never store credentials in client applications
3. **Token handling**: If handling tokens client-side, use secure storage mechanisms
4. **Input validation**: Validate all user inputs before sending to API
5. **Error handling**: Don't expose sensitive information in user-facing error messages

## Additional Resources

### Documentation

- **OpenAPI Specification**: `http://localhost:3000/api/openapi.yaml` - Complete API schema in OpenAPI 3.0.3 format
- **Swagger UI**: `http://localhost:3000/api/` - Interactive API explorer and documentation
- **Library Integration Guide**: See [Library Integration Guide](./LIBRARY_INTEGRATION.md) for Go library integration
- **Specification**: See `docs/SPECIFICATION.md` for detailed architecture and design

### API Reference

- **OpenAPI Spec**: The OpenAPI specification (`/api/openapi.yaml`) is the definitive source for:
  - All available endpoints
  - Request/response schemas
  - Parameter definitions
  - Error response formats
  - Authentication requirements

### Testing Tools

- **Swagger UI**: Interactive API testing at `http://localhost:3000/api/`
- **curl**: Command-line tool for testing API endpoints
- **Postman**: Popular API testing tool (import OpenAPI spec)
- **HTTPie**: User-friendly HTTP client for testing

### TradeStation API

- **TradeStation Developer Portal**: Official TradeStation API documentation
- **OAuth2 Flow**: Standard OAuth2 authorization code flow
- **API Endpoints**: The service uses TradeStation's REST API endpoints internally

### Code Examples

- **Library Examples**: See `library/cmd/` directory for Go library usage examples
- **Server Implementation**: See `server/main.go` for server implementation reference
- **OpenAPI Examples**: OpenAPI spec includes example requests and responses

### Support

For issues, questions, or contributions:
1. Review OpenAPI specification and Swagger UI
2. Check service logs for detailed error messages
3. Review Library Integration Guide for implementation details
4. Check TradeStation API documentation
5. Report issues through appropriate channels
