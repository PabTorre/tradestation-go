<!--
Sync Impact Report:
Version change: N/A → 1.0.0 (initial constitution)
Modified principles: N/A (new)
Added sections: Core Principles (5), Development Workflow, Testing Requirements, Governance
Removed sections: N/A
Templates requiring updates:
  ✅ .specify/templates/plan-template.md (Constitution Check section exists, no changes needed)
  ✅ .specify/templates/spec-template.md (no constitution-specific references)
  ✅ .specify/templates/tasks-template.md (no constitution-specific references)
  ✅ .specify/templates/checklist-template.md (no constitution-specific references)
  ✅ .specify/templates/agent-file-template.md (no constitution-specific references)
Follow-up TODOs: None
-->

# TradeStation Go - Broker Manager Constitution

## Core Principles

### I. No Strategy Logic
The broker manager MUST remain a pure broker interface with no business rules or strategy logic. All order placement, position queries, and market data operations MUST be broker-agnostic and strategy-agnostic. The library MUST accept broker-agnostic order structures and convert them to TradeStation-specific API calls internally. Rationale: This ensures the broker manager can be used by any trading strategy or system without coupling to specific business logic.

### II. Symbol-Level Concurrency Control
Order placement operations MUST use per-symbol mutex locks to prevent concurrent order placement for the same symbol. Each symbol MUST have its own mutex that serializes all order operations for that symbol. Different symbols MAY have orders placed concurrently. Rationale: Prevents race conditions and duplicate orders when multiple strategies or processes attempt to place orders for the same symbol simultaneously.

### III. Order Deduplication
The system MUST prevent duplicate orders within a configurable time window (default: 5 seconds) per symbol. When a duplicate order is detected, the system MUST return an error and log the duplicate attempt. The deduplication window MUST be configurable but MUST have a reasonable default. Rationale: Prevents accidental duplicate orders that could result in unintended position sizes or margin violations.

### IV. Precise Order Management
Order execution accuracy MUST be the highest priority. All order operations MUST include comprehensive error handling, detailed error messages from the broker, and proper status tracking. Order placement MUST validate all required fields before submission. The system MUST track order status and provide accurate order information queries. Rationale: Financial operations require absolute precision; errors in order execution can result in significant financial losses.

### V. Library/Server Separation
The codebase MUST maintain strict separation between the library (`library/`) and server (`server/`) components. The library MUST be a pure TradeStation API client with no HTTP dependencies. The server MUST be a thin HTTP layer that uses the library. This separation MUST allow the library to be used directly in other applications, tested independently, and the server to run as a standalone service. Rationale: Enables code reuse, independent testing, and flexible deployment options.

## Development Workflow

### Code Organization
- All TradeStation API code MUST reside in `library/` package
- Server/HTTP code MUST reside in `server/` package
- Executables MUST reside in `cmd/` directory
- Tests MUST follow Go conventions: same package for unit tests, build tags for integration tests
- Integration tests MUST use `//go:build integration` build tag

### Go Best Practices
- Code MUST follow `gofmt` formatting standards
- All exported functions and types MUST have documentation comments
- Error handling MUST be explicit (no silent failures)
- Context MUST be propagated through all API calls for cancellation and timeouts
- Package structure MUST follow Go standard layout conventions

### Code Review Requirements
- All PRs MUST verify compliance with constitution principles
- Complexity additions MUST be justified in PR description
- Integration tests MUST be included for new API interactions
- Error handling MUST be comprehensive for all external API calls

## Testing Requirements

### Unit Tests
- Unit tests MUST be in the same package as source code (`package tradestation`)
- Unit tests MUST cover: mutex behavior, order deduplication logic, error handling, auth flow
- Test helpers MUST be in `testhelpers.go` with appropriate build tags
- Unit tests MUST run without external dependencies

### Integration Tests
- Integration tests MUST use `//go:build integration` build tag
- Integration tests MUST use TradeStation SIM environment (never LIVE in tests)
- Integration tests MUST cover: real API calls, order placement/cancellation, position queries, market data streaming
- Integration tests MUST be clearly separated from unit tests

### Test Organization
- Test files MUST follow naming: `<source_file>_test.go` for units, `<source_file>_integration_test.go` for integration
- Shared test utilities MUST be in `testhelpers.go`
- Tests MUST be runnable independently: `go test ./library/...` for units, `go test -tags=integration ./library/...` for integration

## Governance

This constitution supersedes all other development practices and guidelines. All code changes, feature additions, and architectural decisions MUST comply with these principles.

**Amendment Procedure**: Amendments to this constitution require:
1. Documentation of the proposed change and rationale
2. Impact analysis on existing codebase and dependent templates
3. Update to version number following semantic versioning (MAJOR.MINOR.PATCH)
4. Propagation of changes to all dependent templates and documentation
5. Update to LAST_AMENDED_DATE

**Versioning Policy**:
- MAJOR: Backward incompatible principle removals or redefinitions
- MINOR: New principle/section added or materially expanded guidance
- PATCH: Clarifications, wording, typo fixes, non-semantic refinements

**Compliance Review**: All PRs and code reviews MUST verify compliance with constitution principles. Violations MUST be justified in the Complexity Tracking section of implementation plans, or the code MUST be refactored to comply.

**Version**: 1.0.0 | **Ratified**: 2025-01-27 | **Last Amended**: 2025-01-27
