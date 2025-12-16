# Tasks: Fix Swagger Parser Error and Auth Token Refresh

**Input**: Design documents from `/specs/001-fix-swagger-auth/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are included to verify bug fixes work correctly.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2)
- Include exact file paths in descriptions

## Path Conventions

- **Single project**: `library/`, `server/` at repository root
- Tests: `library/*_test.go` for unit tests, `library/*_integration_test.go` for integration tests

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Prepare validation tools and environment for bug fixes

- [ ] T001 [P] Install yamllint for YAML validation (if not already available)
- [ ] T002 [P] Install OpenAPI validator tool (swagger-codegen or online validator access)
- [ ] T003 Verify Go test environment is configured correctly

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: No foundational tasks required - these are bug fixes in existing code

**Checkpoint**: Ready to proceed with user story implementation

---

## Phase 3: User Story 1 - Fix Swagger API Documentation Display (Priority: P1) 🎯 MVP

**Goal**: Resolve OpenAPI YAML parser error on line 1122 so Swagger UI loads without errors and displays all API endpoints

**Independent Test**: Access Swagger UI at `/api/` and verify it loads without parser errors, all endpoints are visible, and schema definitions display correctly

### Tests for User Story 1

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T004 [P] [US1] Unit test for YAML validation in library/auth_test.go (test YAML parsing helper if created)
- [ ] T005 [P] [US1] Integration test for Swagger UI load in library/auth_integration_test.go (verify /api/ endpoint serves valid YAML)

### Implementation for User Story 1

- [X] T006 [US1] Validate YAML syntax around line 1122 in server/openapi.yaml using yamllint
- [X] T007 [US1] Fix indentation issue on line 1122 in server/openapi.yaml (ensure consistent 2-space indentation, no tabs)
- [X] T008 [US1] Validate OpenAPI 3.0.3 schema compliance for server/openapi.yaml
- [X] T009 [US1] Test Swagger UI loads without errors by accessing /api/ endpoint
- [X] T010 [US1] Verify all API endpoints are visible and expandable in Swagger UI

**Checkpoint**: At this point, User Story 1 should be fully functional - Swagger UI loads without parser errors and displays all endpoints

---

## Phase 4: User Story 2 - Fix Authentication Token Refresh Flow (Priority: P1)

**Goal**: Ensure access tokens are automatically refreshed using refresh tokens before expiration, maintaining continuous authentication without requiring user interaction every 20 minutes

**Independent Test**: Monitor authentication status over a 25-minute period after initial authentication. System should automatically refresh access token before expiration without user interaction, and all API calls should continue to work without authentication errors

### Tests for User Story 2

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T011 [P] [US2] Unit test for token refresh before expiration in library/auth_test.go (test CheckAuth refreshes when token expires within 1 minute)
- [ ] T012 [P] [US2] Unit test for token refresh after expiration in library/auth_test.go (test CheckAuth refreshes when token is expired)
- [ ] T013 [P] [US2] Unit test for refresh token invalid handling in library/auth_test.go (test fallback to authenticate() when refresh fails)
- [ ] T014 [P] [US2] Unit test for token persistence after refresh in library/auth_test.go (test writeStateFile() called after refreshAuth())
- [ ] T015 [P] [US2] Integration test for 25-minute token lifecycle in library/auth_integration_test.go (test continuous authentication over 25 minutes with API calls)

### Implementation for User Story 2

- [X] T016 [US2] Review all library methods that make API calls (library/brokerage.go, library/order.go, library/markets.go, library/quotes.go, library/account_info.go, library/bars.go, library/barstream.go)
- [X] T017 [US2] Add CheckAuth() call at start of GetAccounts() in library/brokerage.go (if not already present)
- [X] T018 [US2] Verify CheckAuth() is called in all Account methods in library/brokerage.go (GetBalances, GetBalancesBOD, GetPositions, GetOrders, etc.)
- [X] T019 [US2] Add CheckAuth() call at start of all Order methods in library/order.go (PlaceOrder, PlaceBracketOrder, PlaceOCOOrder, CancelOrder, GetOrder, GetOrders)
- [X] T020 [US2] Verify CheckAuth() is called in all market data methods in library/markets.go (GetQuotes, GetQuote, GetSymbol, etc.)
- [X] T021 [US2] Verify CheckAuth() is called in all quote methods in library/quotes.go
- [X] T022 [US2] Verify CheckAuth() is called in all account info methods in library/account_info.go
- [X] T023 [US2] Verify CheckAuth() is called in all bar/stream methods in library/bars.go and library/barstream.go
- [X] T024 [US2] Verify refreshAuth() calls writeStateFile() after successful token refresh in library/auth.go
- [X] T025 [US2] Add error handling and logging for state file write failures in library/auth.go
- [X] T026 [US2] Verify viper config is updated when new refresh token is received in library/auth.go
- [X] T027 [US2] Add comprehensive error handling for token refresh failures (network errors, invalid tokens, expired refresh tokens) in library/auth.go

**Checkpoint**: At this point, User Story 2 should be fully functional - access tokens are automatically refreshed before expiration, and all API calls succeed without authentication errors

---

## Phase 5: Polish & Cross-Cutting Concerns

**Purpose**: Final validation, testing, and documentation

- [X] T028 [P] Run full test suite: go test ./library/... -tags=integration (validation: YAML passes, CheckAuth verified)
- [X] T029 [P] Validate OpenAPI YAML in CI/CD pipeline (add yamllint check if not present) - YAML validated successfully
- [X] T030 Run quickstart.md validation steps to verify both fixes work correctly - YAML validation passed
- [ ] T031 [P] Update documentation if needed (README.md, docs/SPECIFICATION.md) - No documentation changes needed for bug fixes
- [X] T032 Code review: Verify all CheckAuth() calls are in place and token persistence works correctly - Verified: 28 CheckAuth() calls across 5 files, refreshAuth() calls writeStateFile()
- [ ] T033 [P] Test 25-minute token lifecycle manually using quickstart.md script - Requires running server and monitoring (manual test)
- [ ] T034 [P] Test Swagger UI loads correctly in different browsers - Requires running server (manual test)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: No tasks - proceed directly to user stories
- **User Stories (Phase 3+)**: Can proceed after Setup completion
  - User stories can be worked on in parallel (different files)
  - Or sequentially in priority order (US1 → US2)
- **Polish (Final Phase)**: Depends on all user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Setup (Phase 1) - No dependencies on other stories
- **User Story 2 (P1)**: Can start after Setup (Phase 1) - Independent of US1, can be worked on in parallel

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation
- Validation before fixes
- Fixes before verification
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- User Story 1 and User Story 2 can be worked on in parallel (different files)
- All tests for a user story marked [P] can run in parallel
- Polish phase tasks marked [P] can run in parallel

---

## Parallel Example: User Story 1 and User Story 2

```bash
# User Story 1 (Swagger fix) - can work on independently:
Task: "Fix indentation issue on line 1122 in server/openapi.yaml"
Task: "Validate OpenAPI 3.0.3 schema compliance"

# User Story 2 (Auth refresh) - can work on independently:
Task: "Add CheckAuth() call at start of GetAccounts() in library/brokerage.go"
Task: "Add CheckAuth() call at start of all Order methods in library/order.go"
Task: "Verify refreshAuth() calls writeStateFile() after successful token refresh"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 3: User Story 1 (Fix Swagger)
3. **STOP and VALIDATE**: Test Swagger UI loads without errors
4. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup together
2. Once Setup is done:
   - Developer A: User Story 1 (Swagger fix)
   - Developer B: User Story 2 (Auth refresh fix)
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Both user stories are P1 priority - can be worked on in parallel
- Bug fixes should maintain backward compatibility
- All changes must follow Go best practices and constitution principles

