# Data Model: Bars Chart Display

**Feature**: Fix Bars Chart Display and Integrate Mature Charting Library  
**Date**: 2026-01-16  
**Phase**: 1 - Design

## Overview

This feature involves frontend data transformation and visualization. The data model focuses on the JavaScript data structures used for chart rendering, including data transformation from API format to chart library format.

## Entities

### Bar Data (API Format)

**Source**: TradeStation API response from `/api/v1/marketdata/bars/{symbol}`

**Structure**:
```javascript
{
  Bars: [
    {
      TimeStamp: string,        // ISO 8601 timestamp string
      Epoch: number,             // Unix timestamp in milliseconds
      Open: string,               // Price as string
      High: string,               // Price as string
      Low: string,                // Price as string
      Close: string,              // Price as string
      TotalVolume: string,        // Volume as string
      BarStatus: string,          // "Open" or "Closed"
      IsRealtime: boolean,
      IsEndOfHistory: boolean,
      // ... other fields
    }
  ]
}
```

**Characteristics**:
- API may return bars in reverse chronological order (newest first)
- Timestamps may be in `TimeStamp` (ISO string) or `Epoch` (milliseconds)
- OHLC values are strings that must be parsed to numbers
- Some bars may have missing or invalid data

### Processed Bar Data (Internal Format)

**Purpose**: Normalized format after parsing and validation

**Structure**:
```javascript
{
  timestamp: number,      // Unix timestamp in seconds (for TradingView)
  open: number,            // Parsed float
  high: number,            // Parsed float
  low: number,             // Parsed float
  close: number,           // Parsed float
  volume: number,          // Parsed integer
  isValid: boolean,        // Whether bar has valid data
  originalBar: object      // Reference to original API bar object
}
```

**Validation Rules**:
- `timestamp` must be a valid number > 0
- At least one of `open`, `high`, `low`, `close` must be > 0
- `isValid` is `true` only if timestamp is valid and at least one price is > 0

### Chart Data (TradingView Format)

**Purpose**: Format required by TradingView Lightweight Charts library

**Structure**:
```javascript
[
  {
    time: number,          // Unix timestamp in seconds
    open: number,
    high: number,
    low: number,
    close: number
  }
]
```

**Characteristics**:
- Array must be sorted chronologically (oldest to newest)
- `time` is Unix timestamp in seconds (not milliseconds)
- All OHLC values must be numbers (not strings)
- Array should not contain null or undefined values

### Chart Configuration

**Purpose**: Settings for chart display and behavior

**Structure**:
```javascript
{
  width: number,              // Chart container width (auto or pixels)
  height: number,              // Chart container height (600px default)
  layout: {
    background: { color: string },
    textColor: string
  },
  grid: {
    vertLines: { color: string },
    horzLines: { color: string }
  },
  timeScale: {
    timeVisible: boolean,
    secondsVisible: boolean
  },
  crosshair: {
    mode: number              // 0 = normal, 1 = magnet
  }
}
```

## Data Transformations

### Transformation Pipeline

1. **API Response → Processed Bars**
   - Parse `TimeStamp` or `Epoch` to Unix timestamp (seconds)
   - Parse OHLC strings to numbers
   - Validate data (timestamp exists, at least one price > 0)
   - Mark invalid bars

2. **Processed Bars → Sorted Bars**
   - Sort by timestamp (ascending: oldest to newest)
   - Handle edge cases:
     - If API returns reverse order, reverse array
     - If unsorted, sort by timestamp
     - Skip bars with invalid timestamps (log error)

3. **Sorted Bars → Chart Data**
   - Filter out invalid bars
   - Convert to TradingView format:
     - `timestamp` (seconds) → `time`
     - Extract `open`, `high`, `low`, `close`
   - Handle empty/null data:
     - If bar has null values, use previous bar's close price
     - If no previous bar, skip

### Edge Case Handling

**Empty Data**:
- If no bars returned: Display error message "No bars found"
- If all bars invalid: Display error message "No valid bar data"

**Invalid Timestamps**:
- Log error: `console.error('Invalid timestamp for bar:', bar)`
- Skip bar (do not include in chart data)

**Missing OHLC Values**:
- If all OHLC are null/zero: Use previous bar's close price
- If no previous bar: Skip bar

**Chronological Order Issues**:
- Always sort by timestamp before rendering
- Do not assume API returns data in correct order

## State Management

### Chart Instance State

**Purpose**: Track chart instance for cleanup and updates

**Structure**:
```javascript
let barsChart = null;  // TradingView IChartApi instance
```

**Lifecycle**:
1. **Initialization**: Create chart when `fetchBars()` is called
2. **Update**: Destroy existing chart before creating new one
3. **Cleanup**: Call `chart.remove()` when page unloads or new data loaded

### Data State

**Purpose**: Track current chart data for tooltip and interaction

**Structure**:
```javascript
let currentChartData = [];  // Current chart data array
let lastValidClose = null;  // Last valid close price for null handling
```

## Relationships

### Data Flow

```
API Response (Bars[])
    ↓
Parse & Validate (ProcessedBar[])
    ↓
Sort Chronologically (ProcessedBar[])
    ↓
Transform to Chart Format (ChartData[])
    ↓
Render in TradingView Chart
```

### Dependencies

- **API Endpoint**: `/api/v1/marketdata/bars/{symbol}` provides source data
- **TradingView Library**: Consumes chart data format
- **Template**: Contains JavaScript code that performs transformations

## Validation Rules

### Bar Data Validation

1. **Timestamp Validation**:
   - Must have either `TimeStamp` (ISO string) or `Epoch` (number)
   - Parsed timestamp must be > 0
   - Timestamp must be valid date

2. **Price Validation**:
   - At least one of `open`, `high`, `low`, `close` must be > 0
   - Negative prices are valid (for derivatives)
   - Zero prices are invalid (skip bar)

3. **Volume Validation**:
   - Volume can be 0 (valid)
   - Volume must be >= 0

### Chart Data Validation

1. **Array Validation**:
   - Must be non-empty array
   - All elements must have `time`, `open`, `high`, `low`, `close`
   - All values must be numbers (not strings, null, or undefined)

2. **Chronological Validation**:
   - Array must be sorted by `time` (ascending)
   - No duplicate timestamps
   - Time values must be in seconds (not milliseconds)

## Error Handling

### Data Errors

- **No Data**: Display user-friendly error message
- **Invalid Data**: Log to console, skip invalid bars, continue with valid data
- **API Error**: Display error message from API response

### Chart Errors

- **Library Load Failure**: Display error message, fallback to data table only
- **Chart Creation Failure**: Log error, display data table only
- **Rendering Failure**: Log error, attempt to display data table

## Notes

- All data transformations happen in client-side JavaScript
- No backend data model changes required
- Data model is focused on frontend visualization only
- TradingView library handles time axis rendering automatically (ensures correct orientation)
