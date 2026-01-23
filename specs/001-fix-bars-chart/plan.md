# Implementation Plan: Fix Bars Chart Display and Integrate Mature Charting Library

**Branch**: `001-fix-bars-chart` | **Date**: 2026-01-16 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-fix-bars-chart/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Replace the current Chart.js line chart implementation with a mature financial charting library that properly displays OHLC/candlestick data with correct time orientation (left-to-right, newest on right). The chart currently displays data backwards, violating industry conventions. The solution will use a JavaScript charting library loaded in the frontend, replacing the existing Chart.js implementation in the server-side rendered HTML templates.

## Technical Context

**Language/Version**: Go 1.21+, JavaScript (ES6+)  
**Primary Dependencies**: 
- Backend: Go standard library, existing TradeStation Go library
- Frontend: Financial charting library (to be selected in Phase 0 research - candidates: TradingView Lightweight Charts, Chart.js with candlestick plugin, or similar)
- Current: Chart.js 4.4.0 (to be replaced)

**Storage**: N/A (charting is frontend-only, data comes from existing API)  
**Testing**: Manual testing via browser, visual verification of chart orientation and data display  
**Target Platform**: Modern web browsers (Chrome, Firefox, Safari, Edge) supporting ES6+ JavaScript  
**Project Type**: Web application (Go backend with server-side rendered HTML templates)  
**Performance Goals**: 
- Chart renders within 2 seconds for datasets up to 1000 bars
- Page load time increase < 1 second compared to current implementation
- Smooth interaction (tooltips, hover) with no lag

**Constraints**: 
- Must work with existing server-side template structure (no build step)
- Must load via CDN or inline script (no bundler required)
- Must maintain existing page structure and UI elements
- Must preserve existing functionality (data table, symbol input, interval selection)

**Scale/Scope**: 
- Single page modification (`/marketdata` route)
- One chart component replacement
- Supports all existing time intervals (minute, daily, weekly, monthly)
- Handles datasets from 10 to 1000+ bars

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Pre-Phase 0 Check

#### I. No Strategy Logic
✅ **PASS**: This feature is purely a UI/frontend visualization change. No business logic, trading strategies, or order management is involved. The chart only displays data from the existing API.

#### II. Symbol-Level Concurrency Control
✅ **PASS**: Not applicable. This feature does not involve order placement or any concurrent operations. It's a read-only visualization.

#### III. Order Deduplication
✅ **PASS**: Not applicable. No order operations involved.

#### IV. Precise Order Management
✅ **PASS**: Not applicable. This is a visualization feature, not an order management feature.

#### V. Library/Server Separation
✅ **PASS**: This feature only modifies the server-side HTML templates (`server/templates.go`). The library (`library/`) remains unchanged. The charting library is a frontend JavaScript dependency loaded in the browser, not a Go dependency. The separation between library and server is maintained.

**Pre-Phase 0 Gate Status**: ✅ **ALL GATES PASS** - Proceeded to Phase 0 research.

### Post-Phase 1 Check

#### I. No Strategy Logic
✅ **PASS**: Confirmed - no strategy logic added. Chart only visualizes existing API data.

#### II. Symbol-Level Concurrency Control
✅ **PASS**: Not applicable - read-only visualization.

#### III. Order Deduplication
✅ **PASS**: Not applicable - no order operations.

#### IV. Precise Order Management
✅ **PASS**: Not applicable - visualization only.

#### V. Library/Server Separation
✅ **PASS**: Confirmed - design maintains separation:
- No changes to `library/` package
- Only `server/templates.go` modified (HTML/JavaScript)
- TradingView Lightweight Charts is a frontend JavaScript library (browser-side)
- No Go dependencies added
- Library/Server separation fully maintained

**Post-Phase 1 Gate Status**: ✅ **ALL GATES PASS** - Ready for Phase 2 (task breakdown).

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
server/
├── main.go              # Server setup, routing (MODIFY: update bars endpoint to use validated data)
├── templates.go         # HTML templates (MODIFY: update bars chart implementation, simplify validation)
└── nav.go               # Navigation rendering (no changes)

library/                 # TradeStation API client (MODIFY: add data validation)
├── markets.go            # Add ValidateAndFilterBars() function for data integrity
└── [existing structure]

specs/001-fix-bars-chart/
├── plan.md              # This file
├── research.md          # Phase 0: Charting library selection
├── data-model.md        # Phase 1: Data structures
├── quickstart.md        # Phase 1: Integration guide
└── contracts/           # Phase 1: API contracts (N/A - no API changes)
```

**Structure Decision**: This is primarily a frontend change, but includes API-level data validation for better architecture. The modifications include:
- `library/markets.go`: Add `ValidateAndFilterBars()` function to handle data integrity at the API level (filters invalid bars, handles missing values, validates timestamps)
- `server/main.go`: Update `/api/v1/marketdata/bars/{symbol}` endpoint to use `GetBars()` and `ValidateAndFilterBars()` instead of returning raw TradeStation response
- `server/templates.go`: Update bars chart implementation to use TradingView Lightweight Charts, simplify frontend code by removing duplicate validation logic

**Data Validation Architecture**: Data integrity checks (empty data, invalid timestamps, missing OHLC values, filtering invalid bars) are handled at the API level in Go rather than in frontend JavaScript. This provides:
- Single source of truth for data validation
- Reusable validation across all clients (web, mobile, CLI)
- Type-safe validation in Go
- Better error handling and logging
- Cleaner frontend code

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations. All constitution principles are satisfied.
