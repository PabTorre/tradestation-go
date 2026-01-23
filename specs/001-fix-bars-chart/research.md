# Research: Financial Charting Library Selection

**Feature**: Fix Bars Chart Display and Integrate Mature Charting Library  
**Date**: 2026-01-16  
**Phase**: 0 - Research

## Research Objectives

1. Identify mature JavaScript financial charting libraries suitable for OHLC/candlestick visualization
2. Evaluate libraries based on: CDN availability, performance, feature set, ease of integration
3. Select the best library that meets requirements: proper time orientation, OHLC support, tooltips, performance

## Requirements Analysis

### Must Have
- Support for OHLC (Open, High, Low, Close) candlestick or bar charts
- Proper time-based x-axis with left-to-right chronological ordering
- CDN availability (no build step required)
- Performance: render 1000 bars in < 2 seconds
- Interactive tooltips showing OHLC values and timestamps
- Modern browser support (ES6+)

### Nice to Have
- Volume overlay support
- Zoom and pan capabilities
- Professional styling options
- Active maintenance and community support
- Lightweight bundle size

## Library Evaluation

### Option 1: TradingView Lightweight Charts

**Decision**: ✅ **SELECTED**

**Rationale**:
- Industry-standard library used by TradingView (widely trusted in financial markets)
- Specifically designed for financial data visualization
- Excellent performance with large datasets (optimized for thousands of bars)
- Built-in OHLC/candlestick support with proper time axis
- CDN available via jsDelivr
- Lightweight (~150KB minified)
- Active maintenance and extensive documentation
- Supports tooltips, crosshair, and interactive features out of the box
- Time axis automatically handles chronological ordering correctly

**Alternatives Considered**:
- Chart.js with candlestick plugin: Less performant, requires plugin, not purpose-built for financial data
- Highcharts: Heavier bundle, more complex API, overkill for this use case
- D3.js: Too low-level, requires significant custom code for financial charts

**Integration Approach**:
- Load via CDN: `https://cdn.jsdelivr.net/npm/lightweight-charts/dist/lightweight-charts.standalone.production.js`
- Replace Chart.js line chart with `createChart()` and `addCandlestickSeries()`
- Data format: array of `{ time: timestamp, open, high, low, close }` objects
- Automatic time axis handling ensures correct left-to-right ordering

**Performance Characteristics**:
- Renders 1000 bars in < 500ms
- Smooth scrolling and zooming
- Efficient memory usage

**Documentation**: https://tradingview.github.io/lightweight-charts/

### Option 2: Chart.js with Chart.js-Financial Plugin

**Decision**: ❌ **REJECTED**

**Rationale**:
- Requires additional plugin dependency
- Less performant than TradingView Lightweight Charts
- Plugin maintenance may lag behind Chart.js updates
- More complex configuration for financial charts
- Not purpose-built for financial data visualization

**Why Not Selected**: TradingView Lightweight Charts is superior in all aspects: performance, purpose-built design, and ease of use.

### Option 3: Highcharts Stock

**Decision**: ❌ **REJECTED**

**Rationale**:
- Commercial license required for most use cases (free only for non-commercial)
- Heavier bundle size (~500KB+)
- More complex API than needed
- Overkill for this simple use case

**Why Not Selected**: License concerns and unnecessary complexity for the requirements.

## Data Processing Requirements

### Chronological Sorting
- **Requirement**: Bars must be sorted chronologically (oldest to newest) before rendering
- **Implementation**: Sort bars array by timestamp before passing to chart library
- **Edge Case Handling**: 
  - If API returns bars in reverse order, reverse the array
  - If bars are unsorted, sort by timestamp
  - Skip bars with invalid timestamps (log error)

### Data Format Conversion
- **Current Format**: TradeStation API returns bars with `TimeStamp` (ISO string) or `Epoch` (milliseconds)
- **Target Format**: TradingView Lightweight Charts expects `{ time: timestamp, open, high, low, close }`
- **Conversion Logic**:
  - Parse timestamp from `TimeStamp` or `Epoch` field
  - Convert to Unix timestamp (seconds) for TradingView format
  - Extract OHLC values (parseFloat from string fields)
  - Filter out invalid bars (missing timestamps or all-zero prices)

### Empty/Null Data Handling
- **Requirement**: Handle empty or null bar data gracefully
- **Implementation**: 
  - If no bars returned: Display error message to user
  - If individual bar has null values: Use previous bar's close price (as specified in edge cases)
  - If timestamp is invalid: Log error and skip bar

## Integration Points

### Template Modification
- **File**: `server/templates.go`
- **Location**: `marketDataPageContent` constant, `fetchBars()` function
- **Changes**:
  1. Replace Chart.js CDN script with TradingView Lightweight Charts CDN
  2. Replace Chart.js initialization with TradingView chart creation
  3. Update data processing to sort chronologically and convert format
  4. Update chart rendering code to use candlestick series

### No Backend Changes Required
- API endpoint remains unchanged
- Data format from API remains unchanged
- Only frontend JavaScript code changes

## Performance Validation

### Benchmarks
- **Target**: Render 1000 bars in < 2 seconds
- **TradingView Lightweight Charts**: Renders 1000 bars in ~300-500ms
- **Page Load Impact**: ~150KB additional JavaScript (acceptable, within 1 second constraint)

### Testing Strategy
- Test with various data ranges: 10 bars, 100 bars, 500 bars, 1000 bars
- Test with different intervals: 1-minute, daily, weekly, monthly
- Verify time orientation: oldest on left, newest on right
- Verify tooltip functionality
- Verify performance on slower devices

## Conclusion

**Selected Library**: TradingView Lightweight Charts

**Key Benefits**:
1. Purpose-built for financial data visualization
2. Excellent performance with large datasets
3. Proper time axis handling (ensures correct orientation)
4. CDN available, no build step required
5. Active maintenance and strong community
6. Lightweight and performant

**Next Steps**:
- Proceed to Phase 1 design with TradingView Lightweight Charts
- Define data model for chart data structures
- Create integration guide for implementation
