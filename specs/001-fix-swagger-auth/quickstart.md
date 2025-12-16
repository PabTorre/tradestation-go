# Quickstart: Fix Swagger Parser Error and Auth Token Refresh

**Feature**: 001-fix-swagger-auth  
**Date**: 2025-01-27

## Overview

This quickstart guide helps verify that both bugs are fixed:
1. Swagger UI loads without parser errors
2. Authentication tokens are automatically refreshed before expiration

## Prerequisites

- Go 1.20+ installed
- TradeStation API credentials configured (environment variables)
- Server running on `http://localhost:3000`

## Verification Steps

### 1. Verify Swagger UI Loads Without Errors

**Step 1.1**: Start the server
```bash
cd /path/to/tradestation-go
go run server/main.go
```

**Step 1.2**: Open Swagger UI in browser
```
http://localhost:3000/api/
```

**Step 1.3**: Verify no parser errors
- Check browser console (F12 → Console tab)
- Should see no YAML parser errors
- All API endpoints should be visible in the left sidebar
- Click on any endpoint - it should expand and show details

**Step 1.4**: Validate OpenAPI YAML directly
```bash
# Install yamllint if not available
pip install yamllint

# Validate YAML syntax
yamllint server/openapi.yaml

# Should return no errors
```

**Expected Result**: ✅ Swagger UI loads completely, all endpoints visible, no errors in console

### 2. Verify Token Refresh Works Automatically

**Step 2.1**: Authenticate initially
```bash
# Using curl or browser
curl -X POST http://localhost:3000/api/v1/auth \
  -H "Content-Type: application/json" \
  -d '{"force": false}'

# Or visit in browser:
# http://localhost:3000/api/v1/auth
# Click "Authorize" button
```

**Step 2.2**: Check initial auth status
```bash
curl http://localhost:3000/api/v1/auth/status | jq
```

**Expected Response**:
```json
{
  "access_token_valid": true,
  "access_token_seconds_remaining": 1200,
  "refresh_token_present": true,
  "requires_interaction": false
}
```

**Step 2.3**: Monitor token status over time
```bash
# Run this script to check status every 5 minutes
while true; do
  echo "=== $(date) ==="
  curl -s http://localhost:3000/api/v1/auth/status | jq '.access_token_seconds_remaining, .access_token_valid, .refresh_token_present'
  sleep 300  # 5 minutes
done
```

**Step 2.4**: Make API calls during token lifecycle
```bash
# Make API calls at different times
# At T=0 (just authenticated)
curl http://localhost:3000/api/v1/accounts

# At T=15 minutes (token still valid)
curl http://localhost:3000/api/v1/accounts

# At T=21 minutes (token should be refreshed automatically)
curl http://localhost:3000/api/v1/accounts
```

**Expected Result**: ✅ All API calls succeed, token automatically refreshed before expiration

### 3. Verify Token Persistence

**Step 3.1**: Authenticate and verify state file created
```bash
# Check state file exists (path from config)
ls -la ~/.tradestation/state.json  # or configured path
```

**Step 3.2**: Restart server and verify tokens loaded
```bash
# Stop server (Ctrl+C)
# Start server again
go run server/main.go

# Check auth status (should still be authenticated)
curl http://localhost:3000/api/v1/auth/status | jq '.access_token_valid'
```

**Expected Result**: ✅ `access_token_valid: true` - tokens persisted and loaded correctly

### 4. Integration Test: 25-Minute Lifecycle

**Step 4.1**: Run automated test script
```bash
# Create test script
cat > test_token_refresh.sh << 'EOF'
#!/bin/bash
echo "Starting 25-minute token lifecycle test..."

# Authenticate
echo "Authenticating..."
AUTH_RESPONSE=$(curl -s -X POST http://localhost:3000/api/v1/auth \
  -H "Content-Type: application/json" \
  -d '{"force": false}')

echo "Initial auth status:"
curl -s http://localhost:3000/api/v1/auth/status | jq

# Wait and check every 5 minutes
for i in {1..5}; do
  echo ""
  echo "=== Check $i (after $((i*5)) minutes) ==="
  STATUS=$(curl -s http://localhost:3000/api/v1/auth/status)
  echo "$STATUS" | jq '.access_token_seconds_remaining, .access_token_valid, .refresh_token_present'
  
  # Make API call
  echo "Making API call..."
  curl -s http://localhost:3000/api/v1/accounts > /dev/null
  if [ $? -eq 0 ]; then
    echo "✅ API call succeeded"
  else
    echo "❌ API call failed"
    exit 1
  fi
  
  if [ $i -lt 5 ]; then
    echo "Waiting 5 minutes..."
    sleep 300
  fi
done

echo ""
echo "✅ Test completed - token refresh working correctly"
EOF

chmod +x test_token_refresh.sh
./test_token_refresh.sh
```

**Expected Result**: ✅ All checks pass, API calls succeed throughout 25-minute period

## Troubleshooting

### Swagger UI Still Shows Errors

**Check**:
1. Browser cache - try hard refresh (Ctrl+Shift+R)
2. YAML file syntax - run `yamllint server/openapi.yaml`
3. OpenAPI schema - validate with online validator
4. Server logs - check for file read errors

### Token Refresh Not Working

**Check**:
1. Refresh token present: `curl http://localhost:3000/api/v1/auth/status | jq '.refresh_token_present'`
2. Server logs - look for "refreshing access token" messages
3. Network connectivity to TradeStation OAuth endpoint
4. State file permissions - must be writable

### Tokens Not Persisting

**Check**:
1. State file path in config
2. File permissions (must be writable)
3. Disk space available
4. Encryption/decryption working correctly

## Success Criteria Verification

- ✅ **SC-001**: Swagger UI loads without parser errors 100% of the time
- ✅ **SC-002**: All API endpoints visible in Swagger UI
- ✅ **SC-003**: Access tokens refreshed before expiration in 100% of cases
- ✅ **SC-004**: Zero authentication errors over 24-hour period
- ✅ **SC-005**: Token refresh completes within 2 seconds (95th percentile)
- ✅ **SC-006**: Continuous authentication for 7+ days without re-auth

## Next Steps

After verification:
1. Run full test suite: `go test ./library/... -tags=integration`
2. Check server logs for any warnings
3. Monitor production for 24 hours to confirm fix

