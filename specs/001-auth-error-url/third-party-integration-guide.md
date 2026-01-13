# Third-Party Integration Guide: Authentication Error Handling

**Feature**: 001-auth-error-url  
**Date**: 2026-01-13  
**Audience**: Third-party application developers integrating with TradeStation API

## Overview

When your application makes API requests to the TradeStation API server, you may receive HTTP 401 responses indicating that authentication is required. These responses include an `auth_url` field that you can use to redirect users to authenticate. After authentication completes, users can retry their original request.

## Authentication Flow

### Step 1: Make API Request

Your application makes a request to any protected endpoint:

```http
GET /api/v1/accounts HTTP/1.1
Host: api.example.com
```

### Step 2: Handle 401 Response

If authentication is required but not available, you'll receive:

**HTTP Response**:
```http
HTTP/1.1 401 Unauthorized
Content-Type: application/json

{
  "error": "authentication_required",
  "error_description": "Authentication is required to access this resource",
  "auth_url": "https://signin.tradestation.com/authorize?response_type=code&client_id=...&redirect_uri=...&state=...&scope=...&audience=..."
}
```

### Step 3: Extract and Use Authorization URL

Extract the `auth_url` from the response and redirect the user to it.

### Step 4: User Completes Authentication

The user is redirected to TradeStation's authorization page, completes authentication, and is redirected back to the callback URL with an authorization code.

### Step 5: Retry Original Request

After authentication completes, retry the original API request. It should now succeed with a 200 response.

## Implementation Examples

### JavaScript/TypeScript (Browser)

```javascript
/**
 * Makes an authenticated API request, handling authentication flow automatically
 * @param {string} url - API endpoint URL
 * @param {Object} options - Fetch options (method, headers, body, etc.)
 * @returns {Promise<Response>} API response
 */
async function makeAuthenticatedRequest(url, options = {}) {
  // Make initial request
  let response = await fetch(url, {
    ...options,
    credentials: 'include', // Include cookies if using session-based auth
  });

  // Check if authentication is required
  if (response.status === 401) {
    const errorData = await response.json();
    
    // Verify this is an authentication error with auth_url
    if (errorData.error === 'authentication_required' && errorData.auth_url) {
      // Store the original request for retry
      const originalRequest = { url, options };
      sessionStorage.setItem('pendingRequest', JSON.stringify(originalRequest));
      
      // Redirect user to authorization URL
      window.location.href = errorData.auth_url;
      
      // This function will not return - user will be redirected
      // After callback, your app should check for pendingRequest and retry
      return;
    }
    
    // Other 401 errors (shouldn't happen, but handle gracefully)
    throw new Error(errorData.error_description || 'Authentication required');
  }

  // Request succeeded
  return response;
}

/**
 * Call this after OAuth callback completes to retry the original request
 */
async function retryPendingRequest() {
  const pendingRequestStr = sessionStorage.getItem('pendingRequest');
  if (!pendingRequestStr) {
    return; // No pending request
  }

  const pendingRequest = JSON.parse(pendingRequestStr);
  sessionStorage.removeItem('pendingRequest');

  // Retry the original request
  const response = await makeAuthenticatedRequest(
    pendingRequest.url,
    pendingRequest.options
  );

  return response;
}

// Usage example
async function fetchAccounts() {
  try {
    const response = await makeAuthenticatedRequest('/api/v1/accounts');
    if (response) {
      const accounts = await response.json();
      console.log('Accounts:', accounts);
    }
  } catch (error) {
    console.error('Request failed:', error);
  }
}
```

### JavaScript/TypeScript (Node.js)

```typescript
import axios, { AxiosError, AxiosRequestConfig } from 'axios';

interface AuthenticationError {
  error: string;
  error_description: string;
  auth_url: string;
}

/**
 * Makes an authenticated API request, handling authentication flow
 */
async function makeAuthenticatedRequest<T>(
  url: string,
  config?: AxiosRequestConfig
): Promise<T> {
  try {
    const response = await axios.get<T>(url, config);
    return response.data;
  } catch (error) {
    if (axios.isAxiosError(error) && error.response?.status === 401) {
      const authError = error.response.data as AuthenticationError;
      
      if (authError.error === 'authentication_required' && authError.auth_url) {
        // In a server-side application, you would:
        // 1. Store the auth_url and original request context
        // 2. Return a redirect response to the client with auth_url
        // 3. Client handles the OAuth flow
        // 4. After callback, client retries the request
        
        throw new Error(
          `Authentication required. Please visit: ${authError.auth_url}`
        );
      }
    }
    
    throw error;
  }
}

// Usage example
async function getAccounts() {
  try {
    const accounts = await makeAuthenticatedRequest('/api/v1/accounts');
    return accounts;
  } catch (error) {
    if (error.message.includes('Authentication required')) {
      // Handle authentication flow
      console.error('Please authenticate:', error.message);
    } else {
      console.error('Request failed:', error);
    }
  }
}
```

### Python

```python
import requests
from typing import Dict, Any, Optional
from urllib.parse import urlparse, parse_qs

class AuthenticationRequiredError(Exception):
    """Raised when authentication is required"""
    def __init__(self, auth_url: str, message: str):
        self.auth_url = auth_url
        self.message = message
        super().__init__(self.message)

def make_authenticated_request(
    url: str,
    method: str = 'GET',
    headers: Optional[Dict[str, str]] = None,
    **kwargs
) -> requests.Response:
    """
    Makes an authenticated API request, handling authentication flow
    
    Args:
        url: API endpoint URL
        method: HTTP method (GET, POST, etc.)
        headers: Optional request headers
        **kwargs: Additional requests arguments
        
    Returns:
        Response object
        
    Raises:
        AuthenticationRequiredError: If authentication is required
    """
    response = requests.request(method, url, headers=headers, **kwargs)
    
    # Check if authentication is required
    if response.status_code == 401:
        try:
            error_data = response.json()
            
            if (error_data.get('error') == 'authentication_required' and 
                'auth_url' in error_data):
                raise AuthenticationRequiredError(
                    auth_url=error_data['auth_url'],
                    message=error_data.get('error_description', 
                                         'Authentication required')
                )
        except ValueError:
            # Response is not JSON, handle as generic 401
            pass
    
    # Raise for other HTTP errors
    response.raise_for_status()
    return response

# Usage example
def get_accounts():
    """Fetch accounts, handling authentication if needed"""
    try:
        response = make_authenticated_request('http://api.example.com/api/v1/accounts')
        return response.json()
    except AuthenticationRequiredError as e:
        print(f"Authentication required. Please visit: {e.auth_url}")
        # In a web application, you would redirect the user to e.auth_url
        # After OAuth callback, retry the request
        raise
    except requests.RequestException as e:
        print(f"Request failed: {e}")
        raise

# Flask example
from flask import Flask, redirect, request, session, url_for

app = Flask(__name__)

@app.route('/api/v1/accounts')
def accounts():
    try:
        response = make_authenticated_request('http://api.example.com/api/v1/accounts')
        return response.json()
    except AuthenticationRequiredError as e:
        # Store the original request URL for retry
        session['pending_request'] = request.url
        # Redirect user to authorization URL
        return redirect(e.auth_url)

@app.route('/auth/callback')
def auth_callback():
    # Handle OAuth callback
    # After successful authentication, redirect to pending request
    pending_request = session.pop('pending_request', None)
    if pending_request:
        return redirect(pending_request)
    return redirect(url_for('index'))
```

### Go

```go
package main

import (
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "net/url"
)

// AuthenticationError represents an authentication required error
type AuthenticationError struct {
    Error            string `json:"error"`
    ErrorDescription string `json:"error_description"`
    AuthURL          string `json:"auth_url"`
}

func (e *AuthenticationError) Error() string {
    return fmt.Sprintf("authentication required: %s", e.ErrorDescription)
}

// MakeAuthenticatedRequest makes an API request, handling authentication errors
func MakeAuthenticatedRequest(client *http.Client, req *http.Request) (*http.Response, error) {
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }

    // Check if authentication is required
    if resp.StatusCode == http.StatusUnauthorized {
        var authErr AuthenticationError
        if err := json.NewDecoder(resp.Body).Decode(&authErr); err != nil {
            resp.Body.Close()
            return nil, fmt.Errorf("failed to parse auth error: %w", err)
        }
        resp.Body.Close()

        if authErr.Error == "authentication_required" && authErr.AuthURL != "" {
            return nil, &authErr
        }
    }

    return resp, nil
}

// Usage example
func GetAccounts(apiBaseURL string) ([]Account, error) {
    client := &http.Client{}
    req, err := http.NewRequest("GET", apiBaseURL+"/api/v1/accounts", nil)
    if err != nil {
        return nil, err
    }

    resp, err := MakeAuthenticatedRequest(client, req)
    if err != nil {
        var authErr *AuthenticationError
        if errors.As(err, &authErr) {
            // In a web handler, you would redirect to authErr.AuthURL
            return nil, fmt.Errorf("authentication required: visit %s", authErr.AuthURL)
        }
        return nil, err
    }
    defer resp.Body.Close()

    var accounts []Account
    if err := json.NewDecoder(resp.Body).Decode(&accounts); err != nil {
        return nil, err
    }

    return accounts, nil
}

// HTTP handler example
func AccountsHandler(w http.ResponseWriter, r *http.Request) {
    accounts, err := GetAccounts("http://api.example.com")
    if err != nil {
        var authErr *AuthenticationError
        if errors.As(err, &authErr) {
            // Store original request for retry after auth
            session := getSession(r)
            session.Set("pendingRequest", r.URL.String())
            
            // Redirect to authorization URL
            http.Redirect(w, r, authErr.AuthURL, http.StatusFound)
            return
        }
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(accounts)
}
```

## Best Practices

### 1. Always Check for 401 Status

Don't assume all errors are authentication errors. Check the HTTP status code first:

```javascript
if (response.status === 401) {
  // Handle authentication
} else {
  // Handle other errors
}
```

### 2. Verify Error Structure

Before using `auth_url`, verify the error response structure:

```javascript
if (errorData.error === 'authentication_required' && errorData.auth_url) {
  // Safe to use auth_url
}
```

### 3. Store Original Request Context

Before redirecting to `auth_url`, store the original request so you can retry it after authentication:

```javascript
// Store original request
sessionStorage.setItem('pendingRequest', JSON.stringify({
  url: originalUrl,
  method: 'GET',
  headers: originalHeaders
}));

// Redirect to auth
window.location.href = errorData.auth_url;
```

### 4. Handle OAuth Callback

After the user completes authentication, your callback handler should:

1. Verify the callback received a valid authorization code
2. Exchange the code for tokens (if your app handles this)
3. Retry the original request
4. Clear the stored pending request

### 5. Handle Multiple Concurrent Requests

If multiple requests fail with 401 simultaneously:

- Each request will receive a unique `auth_url` with a unique state parameter
- This is secure and expected behavior
- Users only need to authenticate once
- After authentication, all pending requests can be retried

### 6. Error Handling

Always provide fallback error handling:

```javascript
try {
  const response = await makeAuthenticatedRequest(url);
  // Handle success
} catch (error) {
  if (error.auth_url) {
    // Handle authentication required
  } else {
    // Handle other errors (network, server errors, etc.)
    console.error('Request failed:', error);
  }
}
```

### 7. User Experience

- Show a clear message when authentication is required
- Provide a link or button to initiate authentication
- Show loading state during authentication flow
- Provide feedback after successful authentication

## Programmatic Authentication Flow (User Story 2)

This section demonstrates how clients can automatically handle the authentication flow programmatically, including redirecting users, waiting for callback completion, and retrying the original request.

### Complete Flow Example

```javascript
/**
 * Complete programmatic authentication flow with automatic retry
 * This implements User Story 2: Client Handles Authentication Flow Programmatically
 */
class AuthenticatedAPIClient {
  constructor(baseURL) {
    this.baseURL = baseURL;
    this.pendingRequests = new Map(); // Track pending requests by state
  }

  async request(endpoint, options = {}) {
    try {
      const response = await fetch(`${this.baseURL}${endpoint}`, options);
      
      if (response.status === 401) {
        const errorData = await response.json();
        
        if (errorData.error === 'authentication_required' && errorData.auth_url) {
          // Extract state from auth_url for tracking
          const url = new URL(errorData.auth_url);
          const state = url.searchParams.get('state');
          
          // Store original request for retry
          this.pendingRequests.set(state, { endpoint, options });
          
          // Open auth URL (in browser or programmatically)
          if (typeof window !== 'undefined') {
            window.location.href = errorData.auth_url;
          } else {
            // Server-side: return redirect response
            throw new Error(`Authentication required: ${errorData.auth_url}`);
          }
          
          // Wait for callback (in real implementation, use event listener or polling)
          return this.waitForAuthAndRetry(state, endpoint, options);
        }
      }
      
      if (!response.ok) {
        throw new Error(`Request failed: ${response.statusText}`);
      }
      
      return response.json();
    } catch (error) {
      console.error('Request error:', error);
      throw error;
    }
  }

  async waitForAuthAndRetry(state, endpoint, options) {
    // In a real implementation, this would:
    // 1. Listen for OAuth callback completion (via WebSocket, polling, or event)
    // 2. Verify the callback state matches
    // 3. Retry the original request
    // 4. Return the result
    
    return new Promise((resolve, reject) => {
      // Example: Poll for authentication completion
      const checkAuth = setInterval(async () => {
        try {
          const response = await fetch(`${this.baseURL}${endpoint}`, options);
          if (response.ok) {
            clearInterval(checkAuth);
            this.pendingRequests.delete(state);
            resolve(await response.json());
          } else if (response.status !== 401) {
            clearInterval(checkAuth);
            this.pendingRequests.delete(state);
            reject(new Error(`Request failed: ${response.statusText}`));
          }
          // If still 401, continue waiting
        } catch (error) {
          clearInterval(checkAuth);
          this.pendingRequests.delete(state);
          reject(error);
        }
      }, 1000); // Check every second
      
      // Timeout after 5 minutes
      setTimeout(() => {
        clearInterval(checkAuth);
        this.pendingRequests.delete(state);
        reject(new Error('Authentication timeout'));
      }, 300000);
    });
  }
}

// Usage example
const client = new AuthenticatedAPIClient('http://api.example.com/api/v1');

// This will automatically handle authentication if needed
client.request('/accounts')
  .then(accounts => console.log('Accounts:', accounts))
  .catch(error => console.error('Error:', error));
```

### Handling Multiple Concurrent Requests

When multiple requests fail with 401 simultaneously, each will receive a unique `auth_url` with a unique state parameter. This is secure and expected behavior:

```javascript
// Multiple concurrent requests
const requests = [
  client.request('/accounts'),
  client.request('/orders'),
  client.request('/positions')
];

// All requests will receive 401 with unique auth_urls
// User only needs to authenticate once
// After authentication, all requests can be retried
Promise.allSettled(requests)
  .then(results => {
    results.forEach((result, index) => {
      if (result.status === 'fulfilled') {
        console.log(`Request ${index} succeeded:`, result.value);
      } else {
        console.error(`Request ${index} failed:`, result.reason);
      }
    });
  });
```

## Common Integration Patterns

### Pattern 1: Single-Page Application (SPA)

```javascript
// 1. User action triggers API request
async function userAction() {
  try {
    const data = await fetch('/api/v1/endpoint').then(r => r.json());
    displayData(data);
  } catch (error) {
    if (error.auth_url) {
      // Show authentication modal or redirect
      showAuthModal(error.auth_url);
    }
  }
}

// 2. After authentication callback
function handleAuthCallback() {
  // Retry original request
  userAction();
}
```

### Pattern 2: Server-Side Application

```python
# 1. Server receives API request
@app.route('/api/proxy/accounts')
def proxy_accounts():
    try:
        response = make_authenticated_request('http://api.example.com/api/v1/accounts')
        return response.json()
    except AuthenticationRequiredError as e:
        # Store session state
        session['auth_url'] = e.auth_url
        session['return_url'] = request.url
        # Redirect to auth
        return redirect(e.auth_url)

# 2. OAuth callback handler
@app.route('/auth/callback')
def auth_callback():
    # Verify callback, exchange code
    # Redirect back to return_url
    return_url = session.pop('return_url', '/')
    return redirect(return_url)
```

### Pattern 3: Mobile Application

```javascript
// React Native example
async function makeRequest(url) {
  try {
    const response = await fetch(url);
    if (response.status === 401) {
      const error = await response.json();
      if (error.auth_url) {
        // Open auth URL in in-app browser
        await Linking.openURL(error.auth_url);
        // Wait for callback, then retry
        return retryRequest(url);
      }
    }
    return response.json();
  } catch (error) {
    // Handle error
  }
}
```

## Testing Your Integration

### Test Case 1: Unauthenticated Request

1. Clear any stored authentication tokens
2. Make a request to a protected endpoint
3. Verify you receive 401 with `auth_url`
4. Verify `auth_url` is a valid URL

### Test Case 2: Authentication Flow

1. Receive 401 with `auth_url`
2. Redirect to `auth_url`
3. Complete authentication
4. Verify callback receives authorization code
5. Retry original request
6. Verify request succeeds

### Test Case 3: Concurrent Requests

1. Make multiple simultaneous requests without authentication
2. Verify each receives unique `auth_url` (different state parameters)
3. Authenticate once
4. Retry all requests
5. Verify all succeed

## Troubleshooting

### Issue: No `auth_url` in 401 response

**Possible Causes**:
- Server configuration issue
- OAuth2 client ID not configured
- Callback URL not configured

**Solution**: Contact API provider to verify OAuth2 configuration

### Issue: `auth_url` is invalid or malformed

**Possible Causes**:
- Server error in URL generation
- Missing OAuth2 parameters

**Solution**: Log the `auth_url` and verify it contains all required parameters (client_id, redirect_uri, state, scope, audience)

### Issue: Authentication succeeds but retry still fails

**Possible Causes**:
- Tokens not properly stored after authentication
- Callback not completing successfully
- Token expiration

**Solution**: 
- Verify callback endpoint receives and processes authorization code
- Check that tokens are stored and used in subsequent requests
- Verify token expiration handling

### Issue: Multiple authentication redirects

**Possible Causes**:
- Not storing authentication state
- Not checking authentication before redirecting

**Solution**: 
- Store authentication state after successful callback
- Check authentication status before making requests
- Avoid redirect loops by tracking authentication state

## Support

For integration support:
- Review API documentation: [link to API docs]
- Check example implementations: [link to examples]
- Contact support: [support contact]

## Additional Resources

- [OAuth2 Authorization Code Flow](https://oauth.net/2/grant-types/authorization-code/)
- [RFC 6750: OAuth2 Bearer Token Usage](https://tools.ietf.org/html/rfc6750)
- [API Contract Documentation](./contracts/README.md)
- [Quickstart Guide](./quickstart.md)
