# Frontend Tests

Playwright end-to-end tests for the tradestation-go frontend.

## Setup

```bash
cd test
npm install
npx playwright install
```

## Running Tests

```bash
# Run all tests
npm test

# Run with UI mode
npm run test:ui

# Run in headed mode (see browser)
npm run test:headed

# Run in debug mode
npm run test:debug

# Run specific browser
npm run test:chromium
npm run test:firefox
npm run test:webkit

# Run all browsers
npm run test:all-browsers
```

## Test Structure

- `e2e/bars-chart.spec.ts` - Tests for bars chart functionality (Phase 6 validation)

## Test Coverage

The tests cover Phase 6 validation tasks:

- **T029**: Performance validation (chart renders within 2 seconds)
- **T030**: Page load time validation
- **T031**: All supported intervals (minute, daily, weekly, monthly)
- **T032**: Edge cases (invalid symbols, empty data, large datasets)
- **T033**: Data table display
- **T034**: Symbol input and interval/unit selection
- **T035**: JavaScript error checking
- **T036**: Chart styling verification
- **T037**: Multi-browser testing (via Playwright config)
- **T038**: Quickstart.md validation checklist

## Configuration

Tests are configured in `playwright.config.ts`:
- Base URL: `http://localhost:3000` (or `BASE_URL` env var)
- Browsers: Chromium, Firefox, WebKit
- Auto-starts server if not running

## Environment Variables

- `BASE_URL`: Override base URL (default: `http://localhost:3000`)
- `CI`: Set to `true` in CI environments (enables retries, single worker)
