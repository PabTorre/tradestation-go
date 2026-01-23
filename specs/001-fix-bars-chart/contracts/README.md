# API Contracts

**Feature**: Fix Bars Chart Display and Integrate Mature Charting Library  
**Date**: 2026-01-16

## Overview

This feature does not modify any API contracts. The existing API endpoint `/api/v1/marketdata/bars/{symbol}` continues to be used as-is. All changes are frontend-only (JavaScript chart rendering).

## Existing API Contract

### GET /api/v1/marketdata/bars/{symbol}

**Status**: Unchanged - continues to be used by this feature

**Request**:
- Method: GET
- Path Parameter: `symbol` (string)
- Query Parameters:
  - `interval` (string): Bar interval (e.g., "1", "5", "15", "30", "60")
  - `unit` (string): Time unit ("Minute", "Daily", "Weekly", "Monthly")
  - `barsback` (integer, optional): Number of bars to retrieve

**Response**:
```json
{
  "Bars": [
    {
      "TimeStamp": "2026-01-16T10:00:00Z",
      "Epoch": 1705401600000,
      "Open": "150.25",
      "High": "150.50",
      "Low": "150.10",
      "Close": "150.35",
      "TotalVolume": "1000000",
      "BarStatus": "Closed",
      "IsRealtime": false,
      "IsEndOfHistory": false
    }
  ]
}
```

**No Changes Required**: The frontend JavaScript code will continue to consume this API format and transform it for the charting library.
