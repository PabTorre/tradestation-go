# Open Source Readiness Plan - tradestation-go

**License**: MIT License
**Target**: Full open source release on GitHub

## Overview

This document outlines the tasks and checklist for preparing `tradestation-go` for open source release under the MIT License.

## ✅ Completed Security Audit

- Security audit completed - See `SECURITY_AUDIT.md`
- No blocking security issues found
- One minor verification needed (account ID examples in OpenAPI JSON)

## Required Tasks

### 1. License Migration (Apache 2.0 → MIT)

**Current Status**: Codebase uses Apache 2.0 license
**Target**: MIT License

**Files to Update**:
- [ ] Create root `LICENSE` file with MIT License text
- [ ] Update `library/LICENSE` (currently Apache 2.0)
- [ ] Update all source file headers to MIT License
- [ ] Update `library/README.md` license reference

**Files with License Headers** (need to update):
- `library/auth.go` - Line 1-14 (Apache 2.0 header)
- All other `.go` files with Apache 2.0 headers

**Action**: 
1. Create new MIT LICENSE file
2. Update all file headers from Apache 2.0 to MIT
3. Update documentation references

### 2. License Header Template

Replace Apache 2.0 headers with MIT License header:

```go
// Copyright (c) 2024 [Your Name/Organization]
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
```

### 3. Security Verification

- [x] **Verify Account IDs in OpenAPI JSON**: Check if `61999124,68910124` are TradeStation's official example IDs
  - ✅ Replaced with placeholders: `ACCOUNT_ID_1,ACCOUNT_ID_2`
  - ✅ Order IDs also replaced: `ORDER_ID_1,ORDER_ID_2`

**File**: `docs/tradestation_openapi.json`

### 4. Documentation Updates

- [ ] **README.md**: 
  - [ ] Update license section to MIT
  - [ ] Add contribution guidelines section
  - [ ] Add security/credential handling section
  - [ ] Add "Getting Started" section with installation instructions
  - [ ] Add badges (build status, license, Go version, etc.)

- [ ] **CONTRIBUTING.md** (Create new):
  - [ ] Code of conduct
  - [ ] How to contribute
  - [ ] Development setup
  - [ ] Testing guidelines
  - [ ] Pull request process

- [ ] **SECURITY.md** (Create new):
  - [ ] How to report security vulnerabilities
  - [ ] Security best practices for users
  - [ ] Never commit credentials warning

- [ ] **CHANGELOG.md** (Create new or update):
  - [ ] Version history
  - [ ] Breaking changes
  - [ ] Migration guides if needed

### 5. Code Cleanup

- [ ] **Remove internal references**:
  - [ ] Check for any hardcoded internal URLs or paths
  - [ ] Review comments for internal references
  - [ ] Remove any TODO comments with internal context

- [ ] **Code formatting**:
  - [ ] Run `gofmt` on all Go files
  - [ ] Run `golangci-lint` or similar linter
  - [ ] Fix any linting issues

- [ ] **Documentation comments**:
  - [ ] Ensure all exported functions have godoc comments
  - [ ] Verify package documentation is clear

### 6. Repository Setup

- [ ] **GitHub Repository Preparation**:
  - [ ] Create new public repository (or prepare existing)
  - [ ] Set repository description
  - [ ] Add topics/tags (go, tradestation, trading, api, oauth2, etc.)
  - [ ] Set up branch protection rules
  - [ ] Configure issue templates
  - [ ] Set up pull request templates

- [ ] **Git Configuration**:
  - [ ] Ensure `.gitignore` is complete
  - [ ] Remove any sensitive files from git history (if needed)
  - [ ] Tag initial release version (e.g., `v1.0.0`)

### 7. CI/CD Setup (Optional but Recommended)

- [ ] **GitHub Actions**:
  - [ ] Create `.github/workflows/test.yml` for running tests
  - [ ] Create `.github/workflows/lint.yml` for code linting
  - [ ] Create `.github/workflows/release.yml` for automated releases
  - [ ] Set up Go module proxy for dependencies

### 8. Example Files

- [ ] **Create `.env.example`**:
  ```bash
  TRADESTATION_API_KEY=your_api_key_here
  TRADESTATION_SECRET=your_secret_here
  TRADESTATION_ACCOUNT_ID=your_account_id_here
  TRADING_ENVIRONMENT=SIM
  TRADESTATION_KEY_FILE=
  TRADESTATION_STATE_FILE=
  OAUTH2_CALLBACK_PORT=3001
  TRADESTATION_DEBUG=false
  ```

- [ ] **Update documentation** to reference `.env.example`

### 9. Dependencies Review

- [ ] **Check all dependencies**:
  - [ ] Review `go.mod` for all dependencies
  - [ ] Verify all dependencies have compatible licenses
  - [ ] Document any license considerations in README
  - [ ] Update dependencies to latest stable versions

### 10. Testing

- [ ] **Ensure tests are comprehensive**:
  - [ ] Unit tests cover main functionality
  - [ ] Integration tests properly skip without credentials
  - [ ] Tests are documented
  - [ ] Test coverage is reasonable

### 11. Legal Considerations

- [ ] **Copyright notices**:
  - [ ] Decide on copyright holder name(s)
  - [ ] Update all copyright notices consistently
  - [ ] Choose copyright year format (single year vs. range)

- [ ] **Trademark considerations**:
  - [ ] Ensure "TradeStation" trademark is properly attributed
  - [ ] Add disclaimer that this is unofficial/community project
  - [ ] Note that TradeStation is a trademark of its respective owners

### 12. Final Checklist

Before public release:

- [ ] All security audit items addressed
- [ ] License changed to MIT throughout
- [ ] All documentation updated
- [ ] Example files created
- [ ] Code formatted and linted
- [ ] Tests pass
- [ ] README is complete and clear
- [ ] Repository is configured
- [ ] Initial version tagged
- [ ] No sensitive data in repository
- [ ] `.gitignore` is complete

## Implementation Priority

### Phase 1: Critical (Must Do)
1. Verify account IDs in OpenAPI JSON
2. Replace Apache 2.0 with MIT license
3. Update all license headers
4. Create `.env.example`

### Phase 2: Important (Should Do)
5. Update README with MIT license
6. Create CONTRIBUTING.md
7. Create SECURITY.md
8. Code cleanup and formatting

### Phase 3: Nice to Have (Optional)
9. Set up CI/CD
10. Create CHANGELOG.md
11. Repository configuration
12. Dependencies update

## Timeline Estimate

- **Phase 1**: 1-2 hours
- **Phase 2**: 2-3 hours
- **Phase 3**: 2-4 hours

**Total**: 5-9 hours of work

## Post-Release Tasks

After open sourcing:

- [ ] Announce on relevant communities (Reddit, Go forums, etc.)
- [ ] Submit to awesome-go list (if applicable)
- [ ] Monitor issues and pull requests
- [ ] Consider adding to Go package index
- [ ] Set up discussions/community features

## Notes

- This is a standalone library, which makes open sourcing straightforward
- No internal dependencies on proprietary code found
- The codebase is well-structured and documented
- Security practices are solid (environment variables, encryption)

---

**Status**: Ready to begin implementation

**Next Steps**: Start with Phase 1 tasks (License migration and account ID verification)

