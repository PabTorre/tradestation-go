# Implementation Tasks: Authentication Error with Login URL

**Feature**: 001-auth-error-url  
**Branch**: `001-auth-error-url`  
**Generated**: 2026-01-13  
**Spec**: [spec.md](spec.md) | **Plan**: [plan.md](plan.md)

## Summary

This feature enables the server to return HTTP 401 responses with OAuth2 authorization URLs when authentication is required but not available. This allows clients to programmatically discover and redirect users to authenticate.

**MVP Scope**: User Story 1 (P1) - Core authentication error response with auth_url  
**Total Tasks**: 22  
**Parallel Opportunities**: 4 tasks can be executed in parallel

## Implementation Strategy

**MVP First**: Implement User Story 1 to deliver core functionality. User Story 2 is client-side behavior that our implementation already supports.

**Incremental Delivery**:
1. Phase 1: Setup - No setup tasks needed (uses existing infrastructure)
2. Phase 2: Foundational - Create error type and authentication check method
3. Phase 3: User Story 1 - Integrate error handling into library and server
4. Phase 4: User Story 2 - Verify client-side support (documentation/testing)
5. Phase 5: Polish - Edge cases, validation, documentation

## Dependencies

```
Phase 1 (Setup)
    ↓
Phase 2 (Foundational)
    ↓
Phase 3 (User Story 1) ──→ Phase 4 (User Story 2)
    ↓
Phase 5 (Polish)
```

**Story Completion Order**: US1 (P1) must complete before US2 (P2) can be fully validated, though US2 is primarily client-side behavior that our implementation supports.

## Parallel Execution Examples

### User Story 1 (Phase 3)
- T005 [P] [US1] Update GetAccounts() method in library/client.go to call RequiresAuthentication() before API call
- T006 [P] [US1] Update GetAccount() method in library/client.go to call RequiresAuthentication() before API call
- T007 [P] [US1] Update GetBalances() method in library/brokerage.go to call RequiresAuthentication() before API call
- T008 [P] [US1] Update GetPositions() method in library/brokerage.go to call RequiresAuthentication() before API call

These can run in parallel as they modify different functions in different files.

## Phase 1: Setup

**Goal**: Project initialization and infrastructure setup

**Status**: ✅ No setup tasks required - uses existing OAuth2 infrastructure, callback endpoint, and configuration system.

## Phase 2: Foundational

**Goal**: Create core error type and authentication check method that will be used by all library methods

**Independent Test**: Can test by calling `RequiresAuthentication()` with no tokens and verifying it returns `AuthenticationRequiredError` with valid authorization URL.

- [X] T001 Create AuthenticationRequiredError type in library/auth.go with AuthorizationURL and Message fields
- [X] T002 Implement Error() method for AuthenticationRequiredError in library/auth.go to satisfy error interface
- [X] T003 Create RequiresAuthentication() method in library/auth.go that checks token validity and returns AuthenticationRequiredError with auth URL if needed
- [X] T004 Add unit test for RequiresAuthentication() in library/auth_test.go verifying it returns error with valid URL when no tokens exist

## Phase 3: User Story 1 - Client Receives Authentication Error with Login URL

**Goal**: Core functionality - server returns HTTP 401 with auth_url when authentication is required

**Independent Test**: Make unauthenticated request to `/api/v1/accounts`, verify 401 response with `auth_url` field containing valid TradeStation authorization URL.

**Acceptance Criteria**:
- ✅ Server returns HTTP 401 when authentication required
- ✅ Response body contains `error`, `error_description`, and `auth_url` fields
- ✅ `auth_url` is a valid OAuth2 authorization URL
- ✅ Works for all protected endpoints

- [X] T005 [P] [US1] Update GetAccounts() method in library/client.go to call RequiresAuthentication() before API call
- [X] T006 [P] [US1] Update GetAccount() method in library/client.go to call RequiresAuthentication() before API call
- [X] T007 [P] [US1] Update GetBalances() method in library/brokerage.go to call RequiresAuthentication() before API call
- [X] T008 [P] [US1] Update GetPositions() method in library/brokerage.go to call RequiresAuthentication() before API call
- [X] T009 [US1] Update GetOrders() method in library/brokerage.go to call RequiresAuthentication() before API call
- [X] T010 [US1] Update PlaceOrder() method in library/orders.go to call RequiresAuthentication() before API call
- [X] T011 [US1] Create helper function formatAuthErrorResponse() in server/main.go to format AuthenticationRequiredError as HTTP 401 JSON response
- [X] T012 [US1] Update /api/v1/accounts handler in server/main.go to catch AuthenticationRequiredError and return formatted 401 response
- [X] T013 [US1] Update /api/v1/accounts/{id} handler in server/main.go to catch AuthenticationRequiredError and return formatted 401 response
- [X] T014 [US1] Add integration test in test/server/ verifying 401 response with auth_url for unauthenticated requests

## Phase 4: User Story 2 - Client Handles Authentication Flow Programmatically

**Goal**: Verify and document that clients can programmatically handle authentication flow

**Independent Test**: Create test client that receives 401 with auth_url, redirects to URL, completes auth, and retries request successfully.

**Note**: This story is primarily about client-side behavior. Our implementation already supports it by returning auth_url in 401 responses. This phase focuses on verification and documentation.

- [X] T015 [US2] Add integration test in test/server/ verifying client can retry request after authentication completes
- [X] T016 [US2] Update third-party-integration-guide.md with example showing programmatic retry flow

## Phase 5: Polish & Cross-Cutting Concerns

**Goal**: Handle edge cases, add validation, ensure consistency across all endpoints

- [X] T017 Update all remaining protected endpoint handlers in server/main.go to catch AuthenticationRequiredError (orders, quotes, positions endpoints)
- [X] T018 Add validation in RequiresAuthentication() in library/auth.go to handle missing OAuth2 configuration gracefully
- [X] T019 Add unit test in library/auth_test.go for concurrent authentication requests verifying each gets unique auth URL
- [X] T020 Verify non-protected endpoints (/health, /status) never return auth_url in server/main.go
- [X] T021 Add error logging in server/main.go when AuthenticationRequiredError is caught for monitoring
- [X] T022 Update API documentation in docs/ to reflect new 401 error response format with auth_url

## Task Summary

**Total Tasks**: 22  
**By Phase**:
- Phase 1 (Setup): 0 tasks
- Phase 2 (Foundational): 4 tasks
- Phase 3 (User Story 1): 10 tasks
- Phase 4 (User Story 2): 2 tasks
- Phase 5 (Polish): 6 tasks

**By User Story**:
- User Story 1 (P1): 14 tasks (T001-T014)
- User Story 2 (P2): 2 tasks (T015-T016)
- Cross-cutting: 6 tasks (T017-T022)

**Parallel Opportunities**: 4 tasks (T005-T008) can be executed in parallel as they modify different library methods.

**MVP Scope**: Tasks T001-T014 (User Story 1) deliver complete core functionality.
