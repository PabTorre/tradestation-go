# Feature Specification: Authentication Error with Login URL

**Feature Branch**: `001-auth-error-url`  
**Created**: 2026-01-13  
**Status**: Draft  
**Input**: User description: "when we receive a request and find that we need to authenticate, i need to have the error message return with the auth login url, so that the receiving client can go authenticate and then use our callback to provide back the refresh token."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Client Receives Authentication Error with Login URL (Priority: P1)

A client application makes an API request to the TradeStation API server. The request requires authentication, but the server determines that the user is not authenticated (no valid access token or refresh token available). The server returns an error response that includes the authentication login URL, allowing the client to redirect the user to authenticate.

**Why this priority**: This is the core functionality - without this, clients cannot programmatically discover how to authenticate when needed.

**Independent Test**: Can be fully tested by making an unauthenticated API request to any protected endpoint and verifying the error response contains the authentication URL. This delivers immediate value by enabling client applications to handle authentication errors gracefully.

**Acceptance Scenarios**:

1. **Given** a client makes a request to a protected API endpoint (e.g., `/api/v1/accounts`), **When** the server determines authentication is required but no valid tokens exist, **Then** the server returns an HTTP error response (401 Unauthorized) containing a JSON body with an error message and an `auth_url` field containing the TradeStation authorization URL
2. **Given** a client receives an authentication error with `auth_url`, **When** the client redirects the user to that URL, **Then** the user can complete authentication and the callback endpoint receives the authorization code
3. **Given** the callback endpoint receives an authorization code, **When** the server exchanges the code for tokens, **Then** the refresh token is stored and subsequent API requests succeed

---

### User Story 2 - Client Handles Authentication Flow Programmatically (Priority: P2)

A client application receives an authentication error response with the login URL. The client automatically handles the authentication flow by redirecting the user, waiting for the callback, and then retrying the original request.

**Why this priority**: Enables seamless user experience where clients can automatically handle authentication without manual intervention.

**Independent Test**: Can be tested by implementing a client that receives the auth error, opens the auth URL, waits for callback completion, and then retries the original request successfully.

**Acceptance Scenarios**:

1. **Given** a client receives an authentication error with `auth_url`, **When** the client programmatically opens the URL and waits for callback completion, **Then** the client can automatically retry the original request with valid authentication
2. **Given** a client is handling multiple concurrent requests, **When** all requests receive authentication errors, **Then** the client can use the same `auth_url` for all authentication flows without conflicts

---

### Edge Cases

- What happens when the server cannot generate an authentication URL (e.g., missing API key configuration)?
- How does the system handle authentication errors when the callback port is already in use?
- What happens if a client receives an auth error, authenticates, but the original request times out before retry?
- How does the system handle authentication errors for endpoints that don't require authentication (should not return auth URL)?
- What happens when multiple clients request authentication simultaneously - do they get the same or different auth URLs?
- How does the system handle authentication errors when the refresh token exists but is invalid or expired?

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST detect when an API request requires authentication but no valid authentication tokens are available
- **FR-002**: System MUST return an HTTP 401 Unauthorized status code when authentication is required but not present
- **FR-003**: System MUST include an `auth_url` field in the error response JSON body containing the TradeStation OAuth2 authorization URL
- **FR-004**: System MUST include a descriptive error message in the error response indicating authentication is required
- **FR-005**: System MUST generate the authorization URL with the correct OAuth2 parameters (client_id, redirect_uri, state, scopes, audience)
- **FR-006**: System MUST use the configured callback port and URL when generating the authorization URL
- **FR-007**: System MUST ensure the callback endpoint can receive the authorization code and exchange it for tokens
- **FR-008**: System MUST store the refresh token after successful authentication via the callback
- **FR-009**: System MUST NOT return an `auth_url` in error responses for endpoints that do not require authentication
- **FR-010**: System MUST return consistent error response format across all protected endpoints when authentication fails

### Key Entities *(include if feature involves data)*

- **Authentication Error Response**: Contains error message, HTTP status code (401), and the `auth_url` field with the OAuth2 authorization URL
- **Authorization URL**: OAuth2 URL that includes client_id, redirect_uri (callback URL), state parameter, scopes, and audience
- **Callback Endpoint**: Server endpoint that receives the OAuth2 authorization code and state from TradeStation after user authentication

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of authentication-required requests that fail due to missing/invalid tokens return an error response containing the `auth_url` field
- **SC-002**: Clients can successfully redirect users to the provided `auth_url` and complete authentication within 2 minutes
- **SC-003**: After authentication via the callback, 95% of retried requests succeed on the first retry attempt
- **SC-004**: Error response format is consistent across all protected endpoints (no endpoint-specific variations in structure)
- **SC-005**: Authentication URL generation succeeds in under 100 milliseconds
- **SC-006**: Zero authentication errors are returned for endpoints that do not require authentication

## Assumptions

- The OAuth2 callback endpoint (`/auth/callback`) already exists and can handle authorization codes
- The server has access to OAuth2 configuration (client ID, callback port) needed to generate authorization URLs
- Clients are capable of parsing JSON error responses and extracting the `auth_url` field
- The callback URL format follows the pattern `http://localhost:{port}` where port is configurable
- State parameter generation and validation mechanisms are already in place for OAuth2 flow security
- Refresh token storage and persistence mechanisms are already implemented

## Dependencies

- Existing OAuth2 authentication infrastructure (authorization URL generation logic)
- Callback endpoint implementation (`/auth/callback`)
- Token storage and management system
- Configuration system for OAuth2 parameters (client ID, callback port, scopes)
