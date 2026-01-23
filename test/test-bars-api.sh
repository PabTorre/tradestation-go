#!/bin/bash
# Test script for bars API endpoint with validation
# Usage: ./test-bars-api.sh [symbol] [port]

SYMBOL=${1:-"MSFT"}
PORT=${2:-"3000"}
BASE_URL="http://localhost:${PORT}"

echo "Testing Bars API with validation..."
echo "Symbol: ${SYMBOL}"
echo "Port: ${PORT}"
echo ""

# Test 1: Get bars with default parameters
echo "=== Test 1: Get bars (default: 100 bars, Daily) ==="
curl -s "${BASE_URL}/api/v1/marketdata/bars/${SYMBOL}?unit=Daily&barsback=10" | jq '.' | head -30
echo ""

# Test 2: Get bars with minute interval
echo "=== Test 2: Get bars (1-minute interval) ==="
curl -s "${BASE_URL}/api/v1/marketdata/bars/${SYMBOL}?unit=Minute&interval=1&barsback=10" | jq '.' | head -30
echo ""

# Test 3: Check response structure
echo "=== Test 3: Verify response structure ==="
RESPONSE=$(curl -s "${BASE_URL}/api/v1/marketdata/bars/${SYMBOL}?unit=Daily&barsback=5")
if echo "$RESPONSE" | jq -e '.Bars' > /dev/null 2>&1; then
    BAR_COUNT=$(echo "$RESPONSE" | jq '.Bars | length')
    echo "✓ Response has 'Bars' array with ${BAR_COUNT} bars"
    
    # Check first bar structure
    FIRST_BAR=$(echo "$RESPONSE" | jq '.Bars[0]')
    if echo "$FIRST_BAR" | jq -e '.TimeStamp' > /dev/null 2>&1; then
        echo "✓ First bar has TimeStamp: $(echo "$FIRST_BAR" | jq -r '.TimeStamp')"
    fi
    if echo "$FIRST_BAR" | jq -e '.Open' > /dev/null 2>&1; then
        echo "✓ First bar has Open: $(echo "$FIRST_BAR" | jq -r '.Open')"
    fi
    if echo "$FIRST_BAR" | jq -e '.High' > /dev/null 2>&1; then
        echo "✓ First bar has High: $(echo "$FIRST_BAR" | jq -r '.High')"
    fi
    if echo "$FIRST_BAR" | jq -e '.Low' > /dev/null 2>&1; then
        echo "✓ First bar has Low: $(echo "$FIRST_BAR" | jq -r '.Low')"
    fi
    if echo "$FIRST_BAR" | jq -e '.Close' > /dev/null 2>&1; then
        echo "✓ First bar has Close: $(echo "$FIRST_BAR" | jq -r '.Close')"
    fi
else
    echo "✗ Response does not have 'Bars' array"
    echo "Response: $RESPONSE"
fi
echo ""

# Test 4: Test invalid symbol (should return error)
echo "=== Test 4: Invalid symbol (should return error) ==="
curl -s "${BASE_URL}/api/v1/marketdata/bars/INVALID_SYMBOL_XYZ?unit=Daily&barsback=5" | jq '.'
echo ""

echo "=== Testing complete ==="
echo ""
echo "To test the frontend:"
echo "1. Start the server: go run server/main.go"
echo "2. Open browser: http://localhost:${PORT}/marketdata"
echo "3. Enter symbol: ${SYMBOL}"
echo "4. Click 'Get Bars'"
echo "5. Verify chart displays with correct time orientation (oldest left, newest right)"
echo "6. Verify candlesticks display correctly"
echo "7. Verify tooltips show OHLC values"
