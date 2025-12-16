# Implementation Plan: Fix Swagger Parser Error and Auth Token Refresh

**Branch**: `001-fix-swagger-auth` | **Date**: 2025-01-27 | **Spec**: [specs/001-fix-swagger-auth/spec.md](specs/001-fix-swagger-auth/spec.md)
**Input**: Feature specification from `/specs/001-fix-swagger-auth/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

Fix two critical bugs: (1) Resolve OpenAPI YAML parser error on line 1122 that prevents Swagger UI from loading, and (2) Fix authentication token refresh flow to automatically refresh access tokens before expiration, ensuring continuous operation without requiring user re-authentication every 20 minutes.

## Technical Context

**Language/Version**: Go 1.20  
**Primary Dependencies**: 
- `github.com/go-resty/resty/v2` - HTTP client for API calls
- `github.com/lestrrat-go/jwx/v2` - JWT token parsing
- `github.com/sirupsen/logrus` - Logging
- `gopkg.in/yaml.v3` - YAML parsing
- Standard library: `net/http`, `encoding/json`, `os`, `time`

**Storage**: File-based state storage (encrypted state file for tokens, viper configuration)  
**Testing**: Go standard testing (`go test`), integration tests with `//go:build integration` tag  
**Target Platform**: Linux server (WSL2, Docker)  
**Project Type**: Single Go project with library/server separation  
**Performance Goals**: Token refresh operations complete within 2 seconds (95th percentile), zero authentication errors during normal operations  
**Constraints**: 
- Must maintain backward compatibility with existing API clients
- Must not break existing authentication flows
- OpenAPI spec must remain valid OpenAPI 3.0.3
- Token refresh must be transparent to API consumers

**Scale/Scope**: 
- Single service instance
- Continuous operation (24/7)
- Token refresh every ~20 minutes
- Multiple concurrent API calls per symbol (handled by existing mutex system)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Pre-Research Gates

✅ **I. No Strategy Logic**: No violations - fixes are infrastructure/authentication only  
✅ **II. Symbol-Level Concurrency Control**: No violations - not modifying order placement logic  
✅ **III. Order Deduplication**: No violations - not modifying order logic  
✅ **IV. Precise Order Management**: No violations - fixing auth ensures order operations continue reliably  
✅ **V. Library/Server Separation**: No violations - fixes maintain separation:
- OpenAPI fix is in `server/` (Swagger UI)
- Auth refresh fix is in `library/` (core auth logic)

### Code Organization Compliance

✅ All code changes will follow existing structure:
- OpenAPI YAML fix: `server/openapi.yaml`
- Auth refresh fix: `library/auth.go`, `library/client.go`
- Tests: `library/auth_test.go`, `library/auth_integration_test.go`

### Go Best Practices Compliance

✅ All changes will:
- Follow `gofmt` formatting
- Include documentation comments for exported functions
- Use explicit error handling
- Propagate context for cancellation/timeouts

### Testing Requirements Compliance

✅ Tests will:
- Unit tests in same package (`package tradestation`)
- Integration tests with `//go:build integration` tag
- Cover auth flow, token refresh, error handling
- Use TradeStation SIM environment for integration tests

**Gate Status**: ✅ PASS - All constitution principles satisfied

### Post-Design Gates (After Phase 1)

✅ **I. No Strategy Logic**: No violations - design maintains pure broker interface  
✅ **II. Symbol-Level Concurrency Control**: No violations - not modifying concurrency logic  
✅ **III. Order Deduplication**: No violations - not modifying order logic  
✅ **IV. Precise Order Management**: No violations - auth fixes ensure reliable order execution  
✅ **V. Library/Server Separation**: No violations - design maintains strict separation:
- OpenAPI fix isolated to `server/openapi.yaml`
- Auth refresh fix isolated to `library/auth.go` and `library/client.go`
- No cross-package dependencies introduced

### Design Compliance

✅ **Code Organization**: 
- All changes within existing package structure
- No new packages or modules required
- Tests follow existing naming conventions

✅ **Go Best Practices**:
- Design uses standard library patterns
- Error handling follows Go conventions
- Context propagation maintained

✅ **Testing Requirements**:
- Unit tests designed for same package
- Integration tests designed with build tags
- Test coverage for auth flow and error cases

**Post-Design Gate Status**: ✅ PASS - Design complies with all constitution principles

## Project Structure

### Documentation (this feature)

```text
specs/001-fix-swagger-auth/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
tradestation-go/
├── library/              # TradeStation API library
│   ├── auth.go          # Auth logic (token refresh fix)
│   ├── client.go        # Client wrapper (CheckAuth integration)
│   └── *_test.go        # Unit tests
│   └── *_integration_test.go  # Integration tests
│
├── server/               # HTTP server
│   ├── openapi.yaml     # OpenAPI spec (YAML fix)
│   ├── swagger.go       # Swagger UI setup
│   └── main.go          # Server entry point
│
└── cmd/                  # Executables
    └── broker-manager/
```

**Structure Decision**: Existing single-project structure with library/server separation. No structural changes needed. Fixes will be made within existing packages following Go standard layout conventions.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations - complexity tracking not required.
