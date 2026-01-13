# Quickstart: Authentication Error with Login URL

**Feature**: 001-auth-error-url  
**Date**: 2026-01-13

## Overview

When API requests require authentication but no valid tokens are available, the server returns HTTP 401 responses that include the OAuth2 authorization URL. Clients can use this URL to redirect users to authenticate, then retry the original request.

## For API Clients

### Handling Authentication Errors

1. **Make API Request**
   ```bash
   curl -X GET http://localhost:3000/api/v1/accounts
   ```

2. **Receive 401 Response**
   ```json
   {
     "error": "authentication_required",
     "error_description": "Authentication is required to access this resource",
     "auth_url": "https://signin.tradestation.com/authorize?..."
   }
   ```

3. **Extract and Use Authorization URL**
   - Parse JSON response
   - Extract `auth_url` field
   - Redirect user to authorization URL
   - User completes authentication
   - Callback receives authorization code
   - Retry original request

### Example Client Code (JavaScript)

```javascript
async function makeAuthenticatedRequest(url) {
  let response = await fetch(url);
  
  if (response.status === 401) {
    const error = await response.json();
    
    if (error.auth_url) {
      // Redirect user to authenticate
      window.location.href = error.auth_url;
      // After callback, retry request
      return;
    }
  }
  
  return response.json();
}
```

### Example Client Code (Go)

```go
func makeAuthenticatedRequest(client *http.Client, url string) ([]byte, error) {
    resp, err := client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode == http.StatusUnauthorized {
        var authError struct {
            Error            string `json:"error"`
            ErrorDescription string `json:"error_description"`
            AuthURL          string `json:"auth_url"`
        }
        
        if err := json.NewDecoder(resp.Body).Decode(&authError); err != nil {
            return nil, err
        }
        
        // Return auth URL for client to handle
        return nil, fmt.Errorf("authentication required: %s", authError.AuthURL)
    }
    
    return io.ReadAll(resp.Body)
}
```

## For Server Developers

### Implementation Overview

1. **Library Layer** (`library/auth.go`):
   - Add `AuthenticationRequiredError` type
   - Add `RequiresAuthentication()` method that checks auth and returns error with URL
   - Library methods call `RequiresAuthentication()` before API calls

2. **Server Layer** (`server/main.go`):
   - Catch `AuthenticationRequiredError` in handlers
   - Format as HTTP 401 with JSON body containing `auth_url`
   - Return to client

### Key Code Changes

**Library Error Type**:
```go
type AuthenticationRequiredError struct {
    AuthorizationURL string
    Message          string
}

func (e *AuthenticationRequiredError) Error() string {
    return e.Message
}
```

**Server Error Handling**:
```go
accounts, err := client.GetAccounts()
if err != nil {
    var authErr *tradestation.AuthenticationRequiredError
    if errors.As(err, &authErr) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnauthorized)
        json.NewEncoder(w).Encode(map[string]string{
            "error":             "authentication_required",
            "error_description": "Authentication is required to access this resource",
            "auth_url":          authErr.AuthorizationURL,
        })
        return
    }
    // Handle other errors...
}
```

## Testing

### Manual Testing

1. **Clear authentication state**:
   ```bash
   rm ~/.tradestation-state.json
   # Or delete state file configured in environment
   ```

2. **Make unauthenticated request**:
   ```bash
   curl -v http://localhost:3000/api/v1/accounts
   ```

3. **Verify 401 response with auth_url**:
   - Status code: `401 Unauthorized`
   - Content-Type: `application/json`
   - Body contains `auth_url` field

4. **Use auth_url to authenticate**:
   - Open `auth_url` in browser
   - Complete TradeStation authentication
   - Verify callback receives authorization code

5. **Retry original request**:
   - Should succeed with 200 status
   - Should return account data

### Automated Testing

```go
func TestAuthenticationErrorResponse(t *testing.T) {
    // Clear auth state
    // Make request to protected endpoint
    // Verify 401 response
    // Verify auth_url in response body
    // Verify auth_url is valid URL
}
```

## Common Issues

### Issue: No auth_url in 401 response

**Cause**: Authentication error not properly detected or URL generation failed  
**Solution**: Check that `RequiresAuthentication()` is called and URL generation succeeds

### Issue: auth_url is empty

**Cause**: URL generation failed or configuration missing  
**Solution**: Verify OAuth2 configuration (client ID, callback port) is set

### Issue: Multiple concurrent requests get different auth_urls

**Expected Behavior**: Each request gets unique URL with unique state parameter (secure)  
**Solution**: This is correct behavior - each client authenticates independently

## For Third-Party Integrators

If you're integrating this API into a third-party application, see the comprehensive [Third-Party Integration Guide](third-party-integration-guide.md) which includes:

- Complete authentication flow walkthrough
- Implementation examples in JavaScript, Python, Go, and more
- Best practices for handling authentication errors
- Common integration patterns (SPA, server-side, mobile)
- Testing guidelines
- Troubleshooting guide

## Next Steps

- See [data-model.md](data-model.md) for detailed data structures
- See [contracts/](contracts/) for API contract specifications
- See [research.md](research.md) for design decisions
- See [third-party-integration-guide.md](third-party-integration-guide.md) for third-party integration instructions