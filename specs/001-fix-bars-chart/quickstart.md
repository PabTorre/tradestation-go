# Quickstart: Integrating TradingView Lightweight Charts

**Feature**: Fix Bars Chart Display and Integrate Mature Charting Library  
**Date**: 2026-01-16

## Overview

This guide provides step-by-step instructions for replacing the Chart.js line chart with TradingView Lightweight Charts for proper OHLC/candlestick visualization with correct time orientation.

## Prerequisites

- Existing `/marketdata` page with Chart.js implementation
- Access to `server/templates.go` file
- Modern web browser for testing

## Step 1: Replace Chart.js CDN Script

**Location**: `server/templates.go`, `marketDataPageContent` constant

**Find**:
```html
<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0/dist/chart.umd.min.js"></script>
```

**Replace with**:
```html
<script src="https://cdn.jsdelivr.net/npm/lightweight-charts/dist/lightweight-charts.standalone.production.js"></script>
```

## Step 2: Update Chart Initialization

**Location**: `server/templates.go`, `fetchBars()` function (around line 1900-2100)

### 2.1 Remove Chart.js Chart Creation

**Find and remove**:
```javascript
barsChart = new Chart(ctx, {
  type: 'line',
  data: {
    labels: labels,
    datasets: [
      { label: 'Open', data: ohlcData.map(d => d.o), ... },
      { label: 'High', data: ohlcData.map(d => d.h), ... },
      { label: 'Low', data: ohlcData.map(d => d.l), ... },
      { label: 'Close', data: ohlcData.map(d => d.c), ... }
    ]
  },
  options: { ... }
});
```

### 2.2 Add TradingView Chart Creation

**Replace with**:
```javascript
// Create TradingView chart
barsChart = LightweightCharts.createChart(ctx, {
  layout: {
    background: { color: '#0f111a' },
    textColor: '#f4f5fb'
  },
  grid: {
    vertLines: { color: 'rgba(255,255,255,0.08)' },
    horzLines: { color: 'rgba(255,255,255,0.08)' }
  },
  width: ctx.parentElement.clientWidth,
  height: 600,
  timeScale: {
    timeVisible: true,
    secondsVisible: false
  },
  crosshair: {
    mode: LightweightCharts.CrosshairMode.Normal
  }
});

// Add candlestick series
const candlestickSeries = barsChart.addCandlestickSeries({
  upColor: '#5ce3b9',
  downColor: '#ff6b8a',
  borderVisible: true,
  wickUpColor: '#5ce3b9',
  wickDownColor: '#ff6b8a'
});

// Set data (already sorted chronologically)
candlestickSeries.setData(chartData);
```

## Step 3: Update Data Processing

### 3.1 Ensure Chronological Sorting

**Find** (around line 1980):
```javascript
const chronologicalBars = [...bars].reverse();
```

**Replace with** (ensure proper sorting):
```javascript
// Sort bars chronologically (oldest to newest)
const chronologicalBars = [...bars].sort((a, b) => {
  const timeA = parseBarTime(a).getTime();
  const timeB = parseBarTime(b).getTime();
  return timeA - timeB; // Ascending order (oldest first)
});
```

### 3.2 Convert to TradingView Format

**Find** the `ohlcData` mapping (around line 1989):
```javascript
const ohlcData = chronologicalBars.map(b => {
  // ... existing code
  return {
    x: parseBarTime(b).getTime(),
    o: isNaN(open) ? 0 : open,
    h: isNaN(high) ? 0 : high,
    l: isNaN(low) ? 0 : low,
    c: isNaN(close) ? 0 : close
  };
});
```

**Replace with**:
```javascript
// Convert to TradingView format and filter invalid bars
let lastValidClose = null;
const chartData = chronologicalBars
  .map(b => {
    const date = parseBarTime(b);
    if (isNaN(date.getTime())) {
      console.error('Invalid timestamp for bar:', b);
      return null;
    }
    
    const open = parseFloat(b.Open || b.open || '0');
    const high = parseFloat(b.High || b.high || '0');
    const low = parseFloat(b.Low || b.low || '0');
    const close = parseFloat(b.Close || b.close || '0');
    
    // Use previous close if current bar has null/zero values
    const finalOpen = (open > 0 || high > 0 || low > 0 || close > 0) ? open : (lastValidClose || 0);
    const finalHigh = (high > 0) ? high : (lastValidClose || 0);
    const finalLow = (low > 0) ? low : (lastValidClose || 0);
    const finalClose = (close > 0) ? close : (lastValidClose || 0);
    
    if (finalClose > 0) {
      lastValidClose = finalClose;
    }
    
    // Check if bar has valid data
    if (finalOpen === 0 && finalHigh === 0 && finalLow === 0 && finalClose === 0) {
      return null; // Skip invalid bar
    }
    
    return {
      time: Math.floor(date.getTime() / 1000), // Convert to seconds
      open: finalOpen,
      high: finalHigh,
      low: finalLow,
      close: finalClose
    };
  })
  .filter(d => d !== null); // Remove invalid bars
```

## Step 4: Update Chart Destruction

**Find** chart destruction code:
```javascript
if (barsChart) {
  barsChart.destroy();
  barsChart = null;
}
```

**Replace with**:
```javascript
if (barsChart) {
  barsChart.remove();
  barsChart = null;
}
```

## Step 5: Handle Empty Data

**Find** empty data check:
```javascript
if (bars.length === 0) {
  resultsDiv.innerHTML = '<p class="muted">No bars found</p>';
  return;
}
```

**Add after data processing**:
```javascript
if (chartData.length === 0) {
  resultsDiv.innerHTML = '<p style="color: var(--danger);">No valid bar data found</p>';
  return;
}
```

## Step 6: Update Canvas Container

**Find** canvas creation:
```javascript
chartDiv.innerHTML = '<canvas id="bars-chart" style="height: 600px;"></canvas>';
```

**Ensure container has proper styling**:
```javascript
chartDiv.innerHTML = '<div id="bars-chart-container" style="width: 100%; height: 600px;"></div>';
```

**Update chart creation** to use container instead of canvas:
```javascript
const chartContainer = document.getElementById('bars-chart-container');
if (!chartContainer) {
  console.error('Chart container element not found!');
  return;
}

barsChart = LightweightCharts.createChart(chartContainer, {
  // ... chart options
});
```

## Step 7: Remove Unused Code

**Remove**:
- `labels` array creation (not needed for TradingView)
- Chart.js-specific options
- Line chart dataset definitions

## Step 8: Test

1. **Start server**: `go run server/main.go`
2. **Navigate**: `http://localhost:3000/marketdata`
3. **Test scenarios**:
   - Enter symbol (e.g., "MSFT")
   - Select different intervals (1 min, daily, weekly)
   - Verify chart displays left-to-right (oldest on left, newest on right)
   - Verify candlestick visualization
   - Hover over bars to see tooltips
   - Test with various date ranges

## Verification Checklist

- [ ] Chart displays with candlesticks (not lines)
- [ ] Time progresses left-to-right (oldest on left, newest on right)
- [ ] Tooltips show OHLC values when hovering
- [ ] Chart renders within 2 seconds for 1000 bars
- [ ] Empty data shows appropriate error message
- [ ] Invalid bars are skipped (logged to console)
- [ ] Data table still displays correctly
- [ ] All intervals work (minute, daily, weekly, monthly)

## Troubleshooting

### Chart not displaying
- Check browser console for errors
- Verify TradingView library loaded (check Network tab)
- Verify chart container element exists

### Wrong time orientation
- Verify bars are sorted chronologically before rendering
- Check timestamp parsing (should be in seconds for TradingView)

### Performance issues
- Check data volume (should handle 1000 bars easily)
- Verify invalid bars are filtered out before rendering

## Next Steps

After integration:
1. Test with real market data
2. Verify edge cases (empty data, invalid timestamps)
3. Monitor performance with large datasets
4. Consider adding volume overlay if needed
