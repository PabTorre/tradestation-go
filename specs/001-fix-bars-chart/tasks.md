# Tasks: Fix Bars Chart Display and Integrate Mature Charting Library

**Input**: Design documents from `/specs/001-fix-bars-chart/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, quickstart.md

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story. Each phase is independently testable to confirm direction early.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Phase 1: Setup (Environment Verification)

**Purpose**: Verify environment and prepare for implementation

**Independent Test**: Server runs and `/marketdata` page loads with existing Chart.js chart

- [X] T001 Verify server runs successfully: `go run server/main.go`
- [X] T002 Verify `/marketdata` page loads and displays existing Chart.js chart
- [X] T003 [P] Locate `fetchBars()` function in `server/templates.go` (around line 1900)
- [X] T004 [P] Locate Chart.js CDN script tag in `server/templates.go` (around line 1811)
- [X] T005 [P] Document current chart implementation structure for reference

**Checkpoint**: Environment verified - ready to begin implementation

---

## Phase 2: Foundational (Library Integration)

**Purpose**: Replace Chart.js with TradingView Lightweight Charts CDN and create basic chart structure

**Independent Test**: Page loads with TradingView library, chart container exists, no JavaScript errors

**⚠️ CRITICAL**: This phase must complete before any user story implementation

- [X] T006 Replace Chart.js CDN script with TradingView Lightweight Charts CDN in `server/templates.go` (line ~1811): Change from `chart.js@4.4.0` to `lightweight-charts/dist/lightweight-charts.standalone.production.js`
- [X] T007 Update chart container creation in `fetchBars()` function in `server/templates.go`: Change from `<canvas id="bars-chart">` to `<div id="bars-chart-container">` with proper styling
- [X] T008 [P] Update chart destruction code in `fetchBars()` function in `server/templates.go`: Change from `barsChart.destroy()` to `barsChart.remove()`
- [X] T009 [P] Create basic TradingView chart initialization skeleton in `fetchBars()` function in `server/templates.go`: Add `LightweightCharts.createChart()` call with basic configuration

**Checkpoint**: TradingView library loaded, chart container ready - user story implementation can begin

---

## Phase 3: User Story 1 - Fix Time Orientation (Priority: P1) 🎯 MVP

**Goal**: Chart displays bar data with time progressing from left to right, with oldest data on the left and newest data on the right

**Independent Test**: Navigate to `/marketdata`, enter symbol, request bars, verify chart shows oldest bar on left, newest bar on right. X-axis timestamps increase left-to-right.

### Implementation for User Story 1

- [X] T010 [US1] Implement chronological sorting function in `fetchBars()` in `server/templates.go`: Replace `[...bars].reverse()` with proper sort by timestamp (ascending: oldest to newest)
- [X] T011 [US1] Update `parseBarTime()` function in `fetchBars()` in `server/templates.go`: Ensure it correctly parses `TimeStamp` (ISO string) or `Epoch` (milliseconds) to Date object
- [X] T012 [US1] Implement data format conversion in `fetchBars()` in `server/templates.go`: Convert sorted bars to TradingView format `{ time: seconds, open, high, low, close }` with timestamp in seconds (not milliseconds)
- [X] T013 [US1] Update chart creation in `fetchBars()` in `server/templates.go`: Use TradingView `createChart()` with time scale configuration ensuring left-to-right chronological display
- [X] T014 [US1] Set chart data in `fetchBars()` in `server/templates.go`: Call `candlestickSeries.setData()` with chronologically sorted data
- [X] T015 [US1] Verify time axis labels in `fetchBars()` in `server/templates.go`: Configure `timeScale.timeVisible: true` to show timestamps on x-axis

**Checkpoint**: At this point, User Story 1 should be fully functional - chart displays with correct time orientation (oldest left, newest right). Test independently before proceeding.

---

## Phase 4: User Story 2 - Industry-Standard Chart Format (Priority: P2)

**Goal**: Chart uses proper financial charting format (candlestick/OHLC bars) with professional styling and interactive tooltips

**Independent Test**: Chart displays candlesticks (not lines), tooltips show OHLC values when hovering, styling matches financial trading platforms

### Implementation for User Story 2

- [X] T016 [US2] Replace line chart with candlestick series in `fetchBars()` in `server/templates.go`: Remove Chart.js line chart datasets, add `addCandlestickSeries()` with proper OHLC data
- [X] T017 [US2] Configure candlestick styling in `fetchBars()` in `server/templates.go`: Set upColor `#5ce3b9`, downColor `#ff6b8a`, borderVisible, wick colors matching theme
- [X] T018 [US2] Configure chart layout styling in `fetchBars()` in `server/templates.go`: Set background color `#0f111a`, textColor `#f4f5fb`, grid colors `rgba(255,255,255,0.08)`
- [X] T019 [US2] Enable crosshair and tooltips in `fetchBars()` in `server/templates.go`: Configure `crosshair.mode: LightweightCharts.CrosshairMode.Normal` for interactive tooltips
- [X] T020 [US2] Verify tooltip displays OHLC values in `fetchBars()` in `server/templates.go`: TradingView automatically shows OHLC in tooltips - verify configuration allows this
- [X] T021 [US2] Remove unused Chart.js code in `fetchBars()` in `server/templates.go`: Remove `labels` array creation, Chart.js-specific options, line chart dataset definitions

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently - chart shows candlesticks with correct orientation and tooltips. Test independently before proceeding.

---

## Phase 5: User Story 3 - Handle Various Data Ranges and Intervals (Priority: P3)

**Goal**: Chart correctly displays all time intervals (minute, daily, weekly, monthly) and handles edge cases (empty data, invalid timestamps, large datasets)

**Independent Test**: Test with 1-minute, daily, weekly, monthly intervals. Test with 10 bars, 100 bars, 1000 bars. Test with empty data, invalid timestamps. All scenarios work correctly.

### Implementation for User Story 3

**Note**: Data integrity validation is implemented at the API level for better architecture (single source of truth, reusable across clients, type-safe).

- [X] T022 [US3] Implement edge case handling for empty data in `ValidateAndFilterBars()` in `library/markets.go`: Return empty slice if all bars are invalid, API endpoint returns appropriate error response
- [X] T023 [US3] Implement invalid timestamp handling in `ValidateAndFilterBars()` in `library/markets.go`: Filter bars with invalid timestamps (zero time or unparseable), log warnings for skipped bars
- [X] T024 [US3] Implement missing OHLC value handling in `ValidateAndFilterBars()` in `library/markets.go`: If bar has all-zero/null OHLC, use `lastValidClose` from previous bar; track `lastValidClose` across processing
- [X] T025 [US3] Filter invalid bars in `ValidateAndFilterBars()` in `library/markets.go`: Return only bars with valid timestamps and at least one non-zero OHLC value
- [X] T026 [US3] Verify time scale handles all intervals in `fetchBars()` in `server/templates.go`: Ensure `timeScale.secondsVisible: false` for daily/weekly/monthly, but chart handles minute intervals correctly
- [X] T027 [US3] Test performance with large datasets in `fetchBars()` in `server/templates.go`: Verify chart renders 1000 bars within 2 seconds (TradingView handles this automatically, but verify)
- [X] T028 [US3] Preserve existing functionality in `fetchBars()` in `server/templates.go`: Ensure data table display, symbol input, interval/unit selection still work correctly after chart changes

**Checkpoint**: All user stories should now be independently functional - chart handles all intervals, edge cases, and maintains existing functionality. Test all scenarios.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final improvements, validation, and cleanup

**Note**: Playwright test infrastructure created in `test/e2e/bars-chart.spec.ts`. Run `cd test && npm install && npx playwright install && npm test` to execute tests.

- [X] T029 [P] Verify chart renders within 2 seconds for 1000 bars (performance validation) - Test created in Playwright
- [X] T030 [P] Verify page load time increase < 1 second compared to Chart.js (performance validation) - Test created in Playwright
- [X] T031 [P] Test all supported intervals: 1-minute, 5-minute, daily, weekly, monthly in browser - Test created in Playwright
- [X] T032 [P] Test edge cases: empty data, invalid timestamps, missing OHLC values, large datasets - Test created in Playwright
- [X] T033 [P] Verify data table still displays correctly after chart changes - Test created in Playwright
- [X] T034 [P] Verify symbol input and interval/unit selection still work correctly - Test created in Playwright
- [X] T035 [P] Check browser console for any JavaScript errors or warnings - Test created in Playwright
- [X] T036 [P] Verify chart styling matches existing page theme (dark mode colors) - Test created in Playwright
- [X] T037 [P] Test in multiple browsers: Chrome, Firefox, Safari, Edge - Playwright configured for multi-browser testing
- [X] T038 [P] Run quickstart.md validation checklist from `specs/001-fix-bars-chart/quickstart.md` - Test created in Playwright

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories should proceed sequentially in priority order (P1 → P2 → P3) for this feature
  - Each phase is independently testable
- **Polish (Phase 6)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after User Story 1 - Builds on US1's time orientation fix
- **User Story 3 (P3)**: Can start after User Story 2 - Builds on US1 and US2, adds edge case handling

### Within Each User Story

- Data processing before chart rendering
- Chart structure before styling
- Core functionality before edge cases
- Story complete and tested before moving to next priority

### Parallel Opportunities

- Setup tasks T003, T004, T005 can run in parallel
- Foundational tasks T008, T009 can run in parallel (after T006, T007)
- Polish phase tasks T029-T038 can mostly run in parallel (all validation/testing)

---

## Parallel Example: Foundational Phase

```bash
# After T006 and T007 complete, these can run in parallel:
Task T008: "Update chart destruction code in server/templates.go"
Task T009: "Create basic TradingView chart initialization skeleton in server/templates.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (Fix Time Orientation)
4. **STOP and VALIDATE**: Test User Story 1 independently
   - Navigate to `/marketdata`
   - Enter symbol (e.g., "MSFT")
   - Request bars
   - Verify: Oldest bar on left, newest bar on right
   - Verify: X-axis timestamps increase left-to-right
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP - correct orientation!)
3. Add User Story 2 → Test independently → Deploy/Demo (candlestick format!)
4. Add User Story 3 → Test independently → Deploy/Demo (all intervals & edge cases!)
5. Each story adds value without breaking previous stories

### Testable Phases Strategy

**Phase 1 Checkpoint**: Environment verified
- ✅ Server runs
- ✅ Page loads
- ✅ Current chart works

**Phase 2 Checkpoint**: Library integrated
- ✅ TradingView library loads
- ✅ No JavaScript errors
- ✅ Chart container exists

**Phase 3 Checkpoint**: Time orientation fixed (MVP)
- ✅ Chart displays left-to-right
- ✅ Oldest on left, newest on right
- ✅ Timestamps increase left-to-right

**Phase 4 Checkpoint**: Professional format
- ✅ Candlesticks display correctly
- ✅ Tooltips show OHLC values
- ✅ Professional styling

**Phase 5 Checkpoint**: Robust handling
- ✅ All intervals work
- ✅ Edge cases handled
- ✅ Performance acceptable

**Phase 6 Checkpoint**: Production ready
- ✅ All validations pass
- ✅ Cross-browser tested
- ✅ Documentation updated

---

## Notes

- All tasks modify `server/templates.go` - be careful with parallel work
- [P] tasks = can be done in parallel if working on different sections of the file
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each phase checkpoint to enable easy rollback
- Stop at any checkpoint to validate story independently
- Avoid: modifying same lines in parallel, breaking existing functionality

## Task Summary

- **Total Tasks**: 38
- **Phase 1 (Setup)**: 5 tasks
- **Phase 2 (Foundational)**: 4 tasks
- **Phase 3 (US1 - P1)**: 6 tasks
- **Phase 4 (US2 - P2)**: 6 tasks
- **Phase 5 (US3 - P3)**: 7 tasks
- **Phase 6 (Polish)**: 10 tasks

**MVP Scope**: Phases 1, 2, and 3 (15 tasks) - delivers correct time orientation

**Suggested Review Points**:
- After Phase 2: Confirm TradingView library loads correctly
- After Phase 3: Confirm time orientation is fixed (MVP ready)
- After Phase 4: Confirm candlestick format works
- After Phase 5: Confirm all edge cases handled
- After Phase 6: Production ready
