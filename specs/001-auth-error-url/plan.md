# Implementation Plan: Authentication Error with Login URL

**Branch**: `001-auth-error-url` | **Date**: 2026-01-13 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-auth-error-url/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

When API requests require authentication but no valid tokens are available, the server must return HTTP 401 Unauthorized responses that include the OAuth2 authorization URL in the error response body. This enables clients to programmatically discover and redirect users to authenticate, then retry the original request after authentication completes via the callback endpoint.

**Technical Approach**: Extend the existing authentication check flow to detect when authentication is required but missing, generate the authorization URL using existing OAuth2 infrastructure, and return a structured error response that includes the `auth_url` field. The server layer will catch authentication errors and format them as 401 responses with the auth URL.

## Technical Context

**Language/Version**: Go 1.20+  
**Primary Dependencies**: 
- `github.com/go-resty/resty/v2` - HTTP client for TradeStation API calls
- `github.com/lestrrat-go/jwx/v2` - JWT token parsing and validation
- `github.com/sirupsen/logrus` - Structured logging
- `github.com/spf13/viper` - Configuration management
- `github.com/pkg/browser` - Browser opening for OAuth flow
- Standard library: `net/http`, `encoding/json`, `context`, `time`

**Storage**: File-based state storage (encrypted state file for tokens, viper configuration for OAuth2 parameters)  
**Testing**: Go standard testing (`go test`), integration tests with `//go:build integration` tag  
**Target Platform**: Linux server (WSL2, Docker containers)  
**Project Type**: Single Go project with library/server separation  
**Performance Goals**: 
- Authentication URL generation completes in under 100ms (SC-005)
- Error response formatting adds minimal overhead (<10ms to existing error handling)
- No performance degradation for authenticated requests

**Constraints**: 
- Must maintain backward compatibility with existing API clients
- Must not break existing authentication flows (CheckAuth, Authorize, callback handling)
- Error response format must be consistent across all protected endpoints
- Must not return auth_url for endpoints that don't require authentication
- Must handle concurrent authentication requests appropriately

**Scale/Scope**: 
- Single service instance
- Multiple concurrent API clients
- Continuous operation (24/7)
- All protected API endpoints (accounts, orders, positions, quotes, etc.)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Principle V: Library/Server Separation

**Requirement**: The codebase MUST maintain strict separation between the library (`library/`) and server (`server/`) components. The library MUST be a pure TradeStation API client with no HTTP dependencies. The server MUST be a thin HTTP layer that uses the library.

**Compliance Check**:
- ✅ **Library Layer**: Authentication error detection and URL generation will remain in `library/` package. The library will return structured errors (not HTTP-specific) that indicate authentication is required and include the authorization URL.
- ✅ **Server Layer**: The server will catch library authentication errors, format them as HTTP 401 responses with JSON bodies containing the `auth_url` field. No HTTP-specific code will be added to the library.
- ✅ **Separation Maintained**: Library methods will continue to be usable independently without HTTP dependencies. Server handlers will remain thin wrappers around library calls.

**Gate Status**: ✅ **PASS** - Implementation approach maintains strict library/server separation.

### Other Principles

- **Principle I (No Strategy Logic)**: ✅ N/A - Authentication is infrastructure, not strategy logic
- **Principle II (Symbol-Level Concurrency)**: ✅ N/A - Not related to order placement
- **Principle III (Order Deduplication)**: ✅ N/A - Not related to order placement  
- **Principle IV (Precise Order Management)**: ✅ N/A - Not related to order execution

**Overall Gate Status**: ✅ **PASS** - All applicable principles satisfied.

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
library/
├── auth.go              # Authentication logic (OAuth2, token management)
├── client.go            # Client wrapper with AuthStatus
├── api.go               # Core API struct with lastAuthURL
└── [other library files]

server/
├── main.go              # HTTP server, route handlers
└── [other server files]

test/
├── library/             # Library unit and integration tests
└── server/             # Server tests
```

**Structure Decision**: Single Go project with library/server separation. Authentication error detection and URL generation will be added to `library/auth.go` and `library/client.go`. Server error handling will be added to `server/main.go` to catch authentication errors and format HTTP 401 responses. This maintains the strict separation required by Constitution Principle V.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No violations - all constitution principles satisfied. Implementation maintains library/server separation and follows existing patterns.

---

## Phase Completion Summary

### Phase 0: Research ✅

**Completed**: 2026-01-13

- Resolved all research questions regarding authentication error detection, error response format, library/server integration, concurrent requests, and endpoint requirements
- Documented decisions in `research.md`
- No blocking clarifications remain

### Phase 1: Design & Contracts ✅

**Completed**: 2026-01-13

**Generated Artifacts**:
- `data-model.md`: Data structures for `AuthenticationRequiredError` and `AuthenticationErrorResponse`
- `contracts/authentication-error-response.yaml`: OpenAPI 3.0.3 schema for error response format
- `contracts/README.md`: Contract documentation and usage guide
- `quickstart.md`: Developer guide for implementing and using the feature
- `third-party-integration-guide.md`: Comprehensive guide for third-party app teams with implementation examples in multiple languages, best practices, and troubleshooting

**Agent Context**: Updated Cursor IDE context file with Go 1.20+ and file-based storage information

### Phase 2: Tasks

**Status**: Pending `/speckit.tasks` command

Tasks will be generated from this plan and specification.
