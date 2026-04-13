# Static Delivery Acceptance & Architecture Audit

## 1. Verdict
- Overall conclusion: **Partial Pass**

## 2. Scope and Static Verification Boundary
- Reviewed: backend architecture/routes/services/repositories/schema/tests, frontend structure/views/stores/router, docs and test scripts.
- Not reviewed: runtime behavior, deployed environment state, DB migration execution state, browser runtime interactions.
- Intentionally not executed: project startup, Docker, unit/API tests, any external services.
- Manual verification required for: true resumable upload behavior under interruption, daily scheduler execution timing, end-to-end UX behavior under real user sessions.

## 3. Repository / Requirement Mapping Summary
- Prompt core goal mapped: offline intranet pharmaceutical compliance + recruitment + case ledger + files + audit, with RBAC and scope isolation.
- Main implementation areas mapped: `repo/src/backend/internal/{auth,rbac,candidate,match,compliance,caseflow,fileplatform,audit}`, `repo/src/backend/internal/sql/schema.sql`, `repo/src/frontend/views/*`, `repo/src/frontend/stores/*`.
- Tech stack (static evidence):
  - Frontend: Vue 3 + Vue Router + Axios + Vite (`repo/package.json:12`, `repo/package.json:13`, `repo/package.json:14`, `repo/package.json:18`)
  - Backend: Go 1.23 + Gin + MySQL driver (`repo/go.mod:3`, `repo/go.mod:6`, `repo/go.mod:7`)
  - Database: MySQL schema and triggers (`repo/src/backend/internal/sql/schema.sql:1`, `repo/src/backend/internal/sql/schema.sql:141`)

## 4. Section-by-section Review

### 4.1 Hard Gates
#### 4.1.1 Documentation and static verifiability
- Conclusion: **Partial Pass**
- Rationale: core startup/test/env/security notes exist, but docs are Docker-centric and local frontend run/config verification path is incomplete.
- Evidence: `repo/README.md:12`, `repo/README.md:14`, `repo/README.md:37`, `repo/README.md:51`, `repo/README.md:109`
- Manual verification note: local non-Docker full-stack startup path needs human reconstruction.

#### 4.1.2 Material deviation from prompt
- Conclusion: **Partial Pass**
- Rationale: major modules align with prompt, but case attachment handling bypasses the file-platform constraints required by prompt.
- Evidence: `repo/src/backend/internal/fileplatform/service.go:67`, `repo/src/backend/internal/fileplatform/service.go:184`, `repo/src/backend/internal/caseflow/model.go:37`, `repo/src/backend/internal/caseflow/repository.go:119`

### 4.2 Delivery Completeness
#### 4.2.1 Core explicit requirements coverage
- Conclusion: **Partial Pass**
- Rationale: most explicit requirements are present (RBAC/scope/auth/encryption/masking/matching/compliance/case/file/audit), but two core gaps remain: duplicate-case blocking is actor-scoped and case attachments are not forced through indexed/validated file pipeline.
- Evidence: `repo/src/backend/internal/caseflow/repository.go:20`, `repo/src/backend/internal/caseflow/repository.go:26`, `repo/src/backend/internal/fileplatform/service.go:29`, `repo/src/backend/internal/fileplatform/service.go:142`, `repo/src/backend/internal/caseflow/repository.go:119`

#### 4.2.2 End-to-end 0→1 deliverable
- Conclusion: **Pass**
- Rationale: complete multi-module backend, frontend screens, schema, docs, and tests/scripts are present; not a single-file demo.
- Evidence: `repo/src/backend/cmd/server/main.go:10`, `repo/src/backend/internal/app/app.go:93`, `repo/src/frontend/router/index.js:13`, `repo/src/frontend/views/RecruitmentView.vue:1`, `repo/README.md:5`

### 4.3 Engineering and Architecture Quality
#### 4.3.1 Structure and decomposition
- Conclusion: **Pass**
- Rationale: clear handler/service/repository layering and domain separation; no major single-file overloading.
- Evidence: `repo/src/backend/internal/app/app.go:45`, `repo/src/backend/internal/candidate/service.go:15`, `repo/src/backend/internal/candidate/repository.go:32`, `repo/src/backend/internal/compliance/service.go:13`

#### 4.3.2 Maintainability and extensibility
- Conclusion: **Partial Pass**
- Rationale: architecture is maintainable, but frontend hardcodes default scope IDs for forms, reducing tenant portability and correctness.
- Evidence: `repo/src/frontend/views/RecruitmentView.vue:134`, `repo/src/frontend/views/ComplianceView.vue:87`, `repo/src/frontend/views/CasesView.vue:101`

### 4.4 Engineering Details and Professionalism
#### 4.4.1 Error handling/logging/validation/API shape
- Conclusion: **Partial Pass**
- Rationale: good request/error handling, response envelope, request-id logging, and permission middleware exist; however upload format validation is extension-only (content-type/signature not verified).
- Evidence: `repo/src/backend/internal/http/response/response.go:1`, `repo/src/backend/internal/http/middleware/request_log.go:15`, `repo/src/backend/internal/http/middleware/authz.go:55`, `repo/src/backend/internal/fileplatform/service.go:71`

#### 4.4.2 Product-like delivery vs demo
- Conclusion: **Partial Pass**
- Rationale: backend is product-shaped; frontend includes role-aware routes and multiple modules, but several critical actions lack secondary confirmation despite prompt requirement.
- Evidence: `repo/src/frontend/views/RecruitmentView.vue:167`, `repo/src/frontend/views/ComplianceView.vue:116`, `repo/src/frontend/views/CasesView.vue:128`, `repo/src/frontend/views/CasesView.vue:169`

### 4.5 Prompt Understanding and Requirement Fit
#### 4.5.1 Business objective and implicit constraints fit
- Conclusion: **Partial Pass**
- Rationale: strong fit on RBAC/scope, sensitive data controls, matching explainability, compliance restriction logic, and append-only audit; gaps remain on attachment governance and duplicate-block semantics.
- Evidence: `repo/src/backend/internal/auth/service.go:38`, `repo/src/backend/internal/security/masking.go:1`, `repo/src/backend/internal/match/service.go:130`, `repo/src/backend/internal/compliance/service.go:141`, `repo/src/backend/internal/sql/schema.sql:141`, `repo/src/backend/internal/caseflow/repository.go:20`

### 4.6 Aesthetics (frontend/full-stack)
#### 4.6.1 Visual and interaction design quality
- Conclusion: **Pass**
- Rationale: layout hierarchy, consistent controls, module separation, empty/loading states, and feedback toasts are present; interaction polish is basic but coherent.
- Evidence: `repo/src/frontend/App.vue:3`, `repo/src/frontend/views/RecruitmentView.vue:16`, `repo/src/frontend/components/EmptyState.vue:1`, `repo/src/frontend/components/LoadingState.vue:1`, `repo/src/frontend/components/GlobalToasts.vue:1`

## 5. Issues / Suggestions (Severity-Rated)

### Blocker / High
1. **Severity: High**  
   **Title:** Duplicate case blocking is per-actor, not global duplicate prevention  
   **Conclusion:** Fail against prompt duplicate-submission intent  
   **Evidence:** `repo/src/backend/internal/caseflow/repository.go:20`, `repo/src/backend/internal/caseflow/repository.go:21`, `repo/src/backend/internal/caseflow/repository.go:26`  
   **Impact:** Same case payload can be submitted within 5 minutes by a different operator, creating duplicate ledger records.  
   **Minimum actionable fix:** Remove `actorID` from fingerprint key (or add separate global fingerprint), enforce 5-minute duplicate lock on business payload independent of actor.

2. **Severity: High**  
   **Title:** Case attachment archiving bypasses file validation/index pipeline  
   **Conclusion:** Fail for prompt attachment governance consistency  
   **Evidence:** `repo/src/backend/internal/caseflow/model.go:37`, `repo/src/backend/internal/caseflow/repository.go:119`, `repo/src/backend/internal/fileplatform/service.go:71`, `repo/src/backend/internal/fileplatform/service.go:184`  
   **Impact:** Case records can store arbitrary attachment path strings without whitelist/SHA256/index/scope checks from file platform, weakening integrity and traceability.  
   **Minimum actionable fix:** Replace raw `attachment_path` writes with `file_id` references produced only via file-platform upload flow; enforce whitelist/hash/index at one entry point.

### Medium
3. **Severity: Medium**  
   **Title:** Secondary confirmation is inconsistent across sensitive operations  
   **Conclusion:** Partial Fail against UX constraint  
   **Evidence:** `repo/src/frontend/views/RecruitmentView.vue:167`, `repo/src/frontend/views/ComplianceView.vue:116`, `repo/src/frontend/views/CasesView.vue:128`, `repo/src/frontend/views/CasesView.vue:153`, `repo/src/frontend/views/CasesView.vue:169`  
   **Impact:** destructive or sensitive operations (create/status/assignment/record) can execute without explicit second confirmation.  
   **Minimum actionable fix:** enforce confirm modal on all high-impact write actions, not only merge/deactivate/restriction check.

4. **Severity: Medium**  
   **Title:** Frontend form defaults hardcode scope identifiers  
   **Conclusion:** Partial Fail for role/scope-driven behavior  
   **Evidence:** `repo/src/frontend/views/RecruitmentView.vue:134`, `repo/src/frontend/views/ComplianceView.vue:87`, `repo/src/frontend/views/CasesView.vue:101`  
   **Impact:** users may submit incorrect scope values; weakens correctness and portability across institutions.  
   **Minimum actionable fix:** prefill from authenticated effective scope and require explicit selectable scope within allowed set.

5. **Severity: Medium**  
   **Title:** Upload format validation is extension-only  
   **Conclusion:** Partial Fail for robust file validation  
   **Evidence:** `repo/src/backend/internal/fileplatform/service.go:71`, `repo/src/backend/internal/fileplatform/service.go:72`  
   **Impact:** renamed/malicious files can pass whitelist check.  
   **Minimum actionable fix:** add MIME sniffing/signature checks and reject mismatches.

### Low
6. **Severity: Low**  
   **Title:** Local non-Docker full-stack verification path is underspecified  
   **Conclusion:** Partial Pass documentation quality  
   **Evidence:** `repo/README.md:14`, `repo/README.md:37`  
   **Impact:** increases onboarding/review friction.  
   **Minimum actionable fix:** add explicit frontend local run + env sample + backend/frontend combined local flow.

## 6. Security Review Summary
- **Authentication entry points:** **Pass**  
  Evidence: login/logout/me endpoints and token validation exist (`repo/src/backend/internal/app/app.go:96`, `repo/src/backend/internal/auth/service.go:38`, `repo/src/backend/internal/auth/model.go:5`).
- **Route-level authorization:** **Pass**  
  Evidence: route permission middleware on protected groups (`repo/src/backend/internal/app/app.go:101`, `repo/src/backend/internal/http/middleware/authz.go:55`).
- **Object-level authorization:** **Partial Pass**  
  Evidence: scoped `GetByIDScoped` and fee target-row authorization are implemented (`repo/src/backend/internal/candidate/repository.go:281`, `repo/src/backend/internal/fee/service.go:42`), but case attachments can bypass file-object governance (`repo/src/backend/internal/caseflow/repository.go:119`).
- **Function-level authorization:** **Pass**  
  Evidence: granular permissions per operation (`repo/src/backend/internal/app/app.go:148`, `repo/src/backend/internal/app/app.go:265`).
- **Tenant / user isolation:** **Partial Pass**  
  Evidence: scope filters and upload ownership checks exist (`repo/src/backend/internal/compliance/repository.go:433`, `repo/src/backend/internal/fileplatform/service.go:162`); duplicate-case guard is actor-dependent (`repo/src/backend/internal/caseflow/repository.go:20`).
- **Admin / internal / debug protection:** **Pass**  
  Evidence: RBAC debug and role update endpoints are permission-gated (`repo/src/backend/internal/app/app.go:110`, `repo/src/backend/internal/app/app.go:114`).

## 7. Tests and Logging Review
- **Unit tests:** **Partial Pass**  
  Core modules have tests for auth, scope guards, matching reasons, masking, config hardening (`repo/src/backend/internal/auth/service_test.go:9`, `repo/src/backend/internal/candidate/security_scope_test.go:48`, `repo/src/backend/internal/match/service_test.go:5`, `repo/src/backend/internal/config/config_test.go:17`), but no meaningful end-to-end assertion for case duplicate semantics across different actors.
- **API / integration tests:** **Partial Pass**  
  API script exists and checks 401/403/404/409/logout/audit trigger (`repo/API_tests/run_api_tests.sh:83`, `repo/API_tests/run_api_tests.sh:127`, `repo/API_tests/run_api_tests.sh:118`, `repo/API_tests/run_api_tests.sh:154`), but is shell-driven and narrow.
- **Logging categories / observability:** **Pass**  
  request/error logging + request id + audit source metadata present (`repo/src/backend/internal/http/middleware/request_log.go:15`, `repo/src/backend/internal/http/middleware/request_id.go:1`, `repo/src/backend/internal/http/handler/request_source.go:9`).
- **Sensitive-data leakage risk in logs / responses:** **Partial Pass**  
  Sensitive fields are masked in responses (`repo/src/backend/internal/candidate/service.go:478`, `repo/src/backend/internal/auth/service.go:98`) and logs do not explicitly print payloads (`repo/src/backend/internal/http/middleware/request_log.go:15`), but backup export contains `storage_path` metadata (`repo/src/backend/internal/fileplatform/service.go:546`) that may be sensitive operational data.

## 8. Test Coverage Assessment (Static Audit)

### 8.1 Test Overview
- Unit tests exist under backend internal modules (`repo/src/backend/internal/**/*_test.go`), executed by `go test` wrapper (`repo/unit_tests/run_unit_tests.sh:14`).
- API/integration shell tests exist (`repo/API_tests/run_api_tests.sh:1`), with curl+mysql assertions.
- Test frameworks/tools: Go `testing` package and bash/curl/mysql scripts (`repo/src/backend/internal/auth/service_test.go:1`, `repo/API_tests/run_api_tests.sh:35`).
- Documentation provides test commands (`repo/README.md:109`, `repo/README.md:129`).

### 8.2 Coverage Mapping Table
| Requirement / Risk Point | Mapped Test Case(s) | Key Assertion / Fixture / Mock | Coverage Assessment | Gap | Minimum Test Addition |
|---|---|---|---|---|---|
| Auth password policy + session invalidation | `repo/API_tests/run_api_tests.sh:74`, `repo/API_tests/run_api_tests.sh:171` | 400 for short password; 401 after logout | basically covered | no Go-level handler test for malformed auth headers across endpoints | add middleware+auth handler table tests for auth header variants |
| Route authz 401/403 guards | `repo/src/backend/internal/http/middleware/authz_test.go:13`, `repo/API_tests/run_api_tests.sh:83` | unauthenticated=401, missing permission=403 | sufficient | not all high-risk routes sampled | add table-driven route matrix for key protected endpoints |
| Candidate scope/object controls | `repo/src/backend/internal/candidate/security_scope_test.go:48`, `repo/src/backend/internal/candidate/import_scope_test.go:1` | duplicate target out-of-scope denied; import scope preflight | basically covered | no repository-level SQL tests for complex scope filters | add DB-backed tests for mixed institution/department/team scope combinations |
| Case duplicate 5-minute blocking | `repo/API_tests/run_api_tests.sh:118` | second identical request returns 409 | insufficient | does not test cross-actor duplicate; current logic includes actor in fingerprint | add test with different users/tokens proving global duplicate blocking requirement |
| Compliance restriction enforcement | `repo/API_tests/run_api_tests.sh:145`, `repo/src/backend/internal/compliance/service_scope_test.go:10` | cross-scope restriction denied; out-of-scope create denied | basically covered | no automated tests for 7-day frequency boundary and timezone edge | add tests around exactly 7-day window boundaries |
| File upload ownership + scope checks | `repo/src/backend/internal/fileplatform/service_authz_test.go:9`, `repo/src/backend/internal/fileplatform/security_static_test.go:29` | reference shape + unsupported type + static guard clauses | insufficient | mostly static/string tests; little DB-backed behavioral proof | add integration tests for non-owner chunk/complete and out-of-scope linked references |
| Audit append-only and source trace | `repo/API_tests/run_api_tests.sh:154`, `repo/src/backend/internal/http/handler/request_source_test.go:12`, `repo/src/backend/internal/audit/static_coverage_test.go:74` | trigger blocks update; source format includes ip/route/request_id | basically covered | no export filtering regression tests for each entity type | add scoped query tests for candidate/qualification/case/file/fee/permission_change |
| Sensitive masking | `repo/src/backend/internal/security/masking_test.go:5` | masking format and deterministic secure index | sufficient | no API response-level assertions for masked fields | add handler-level response payload tests |

### 8.3 Security Coverage Audit
- **authentication:** basically covered (API + unit checks exist), but not exhaustive malformed-token permutations.
- **route authorization:** basically covered for middleware and selected endpoints; severe route miswires could still escape if not in sampled tests.
- **object-level authorization:** insufficient for attachments/case-file linkage path; current tests do not defend this root-cause gap.
- **tenant / data isolation:** basically covered in several service-scope tests, but cross-dimension scope edge cases remain under-tested.
- **admin / internal protection:** basically covered by route permission wiring and RBAC unit checks; minimal direct API tests for admin routes.

### 8.4 Final Coverage Judgment
- **Partial Pass**
- Major risks covered: auth basics, middleware guard paths, key scope-deny flows, append-only audit trigger.
- Major uncovered risks: global duplicate-case semantics and attachment governance path could still allow severe defects while tests remain green.

## 9. Final Notes
- This is a static-only assessment; runtime assertions were not made.
- Strongest architecture elements: layered backend design, RBAC+scope middleware, encryption/masking strategy, append-only DB trigger controls.
- Highest-priority remediation should focus on duplicate-case semantics and case attachment/file-governance unification.
# Static Delivery Acceptance & Architecture Audit

## 1. Verdict
- **Overall conclusion: Fail**
- Primary reason: material authorization/data-isolation defects allow cross-scope record mutation/merge in core domains, violating Prompt-mandated RBAC+scope secondary validation and tenant isolation.

## 2. Scope and Static Verification Boundary
- **Reviewed:** backend Go/Gin code, SQL schema, frontend Vue code, README/docs, route wiring, middleware, domain services/repositories, unit/API test scripts and test files.
- **Not reviewed/executed:** runtime behavior, deployed DB state, Docker runtime, browser runtime behavior, external services.
- **Intentionally not executed:** project startup, Docker, tests, API calls (per static-only constraints).
- **Manual verification required:** production secret injection, actual DB trigger enforcement in deployed instance, runtime upload/resume behavior under network interruption, UI interaction quality in browser.

## 3. Repository / Requirement Mapping Summary
- Prompt goal maps to modules:
  - Recruitment: `candidate`, `match`
  - Compliance: `compliance`
  - Case ledger: `caseflow`
  - Auth/RBAC/scope: `auth`, `rbac`, `http/middleware`
  - Files/attachments/import-export/audit: `fileplatform`, `audit`
  - Frontend UX/RBAC menus: `src/frontend`
- Major constraints mapped: bcrypt auth + 8h session TTL, RBAC + scope checks, encryption/masking of phone/ID, append-only audit triggers, file whitelist + SHA256 dedupe + chunk uploads.

## 4. Section-by-section Review

### 4.1 Hard Gates

#### 4.1.1 Documentation and static verifiability
- **Conclusion: Partial Pass**
- **Rationale:** README provides architecture, run/test commands, env vars, key APIs, and manual verification checklist; code entry points align with docs.
- **Evidence:** `repo/README.md:5`, `repo/README.md:12`, `repo/README.md:51`, `repo/src/backend/cmd/server/main.go:10`, `repo/src/backend/internal/app/app.go:93`
- **Manual verification note:** Docker/test commands are documented but runtime outcomes are not statically confirmable.

#### 4.1.2 Material deviation from Prompt
- **Conclusion: Fail**
- **Rationale:** core security requirement ("APIs undergo secondary role+scope validation") is materially broken by cross-scope mutation paths in candidate/compliance/fee flows.
- **Evidence:** `repo/src/backend/internal/candidate/service.go:92`, `repo/src/backend/internal/candidate/repository.go:97`, `repo/src/backend/internal/candidate/service.go:117`, `repo/src/backend/internal/compliance/service.go:85`, `repo/src/backend/internal/fee/service.go:39`

### 4.2 Delivery Completeness

#### 4.2.1 Core explicit requirements coverage
- **Conclusion: Partial Pass**
- **Rationale:** most functional domains exist; however, file upload frontend sends unsupported entity reference and cannot complete intended flow; scope-security gaps undermine required data-scope guarantees.
- **Evidence:** `repo/src/backend/internal/fileplatform/service.go:665`, `repo/src/frontend/views/FilesView.vue:48`, `repo/src/backend/internal/fileplatform/service.go:687`

#### 4.2.2 End-to-end 0→1 deliverable vs demo fragment
- **Conclusion: Partial Pass**
- **Rationale:** repository is full-stack with modular backend/frontend/docs/tests; still has implementation defects that prevent acceptance-level confidence.
- **Evidence:** `repo/README.md:7`, `repo/src/frontend/router/index.js:13`, `repo/src/backend/internal/app/app.go:101`

### 4.3 Engineering and Architecture Quality

#### 4.3.1 Structure and decomposition
- **Conclusion: Pass**
- **Rationale:** clear layered modules (handler/service/repository), domain segregation, centralized middleware and response envelope.
- **Evidence:** `repo/src/backend/internal/app/app.go:45`, `repo/src/backend/internal/http/handler/candidate_handler.go:16`, `repo/src/backend/internal/http/middleware/authz.go:16`

#### 4.3.2 Maintainability/extensibility
- **Conclusion: Partial Pass**
- **Rationale:** generally maintainable modular structure, but repeated scope-filter temp-table patterns and inconsistent object-level authorization create extension risk and subtle security bugs.
- **Evidence:** `repo/src/backend/internal/candidate/repository.go:172`, `repo/src/backend/internal/compliance/repository.go:433`, `repo/src/backend/internal/fileplatform/service.go:475`

### 4.4 Engineering Details and Professionalism

#### 4.4.1 Error handling/logging/validation/API design
- **Conclusion: Partial Pass**
- **Rationale:** consistent JSON error codes and request IDs; validation exists in many flows; however, audit `source` column likely too short for required request-source fidelity and may truncate.
- **Evidence:** `repo/src/backend/internal/http/response/response.go:12`, `repo/src/backend/internal/http/middleware/request_id.go:10`, `repo/src/backend/internal/http/handler/request_source.go:11`, `repo/src/backend/internal/sql/schema.sql:133`
- **Manual verification note:** whether DB truncates or rejects long `source` depends on SQL mode.

#### 4.4.2 Product-like implementation vs demo
- **Conclusion: Partial Pass**
- **Rationale:** looks like a real service with auth, modules, persistence, and tests, but critical security and integration defects prevent production-grade acceptance.
- **Evidence:** `repo/src/backend/internal/sql/schema.sql:1`, `repo/src/backend/internal/app/app.go:93`, `repo/unit_tests/run_unit_tests.sh:13`

### 4.5 Prompt Understanding and Requirement Fit

#### 4.5.1 Business goal/scenario/constraints fit
- **Conclusion: Partial Pass**
- **Rationale:** functional alignment is broad (recruitment/compliance/case/audit/files), yet prompt-critical constraints on robust scope enforcement are violated in core write paths.
- **Evidence:** `repo/src/backend/internal/candidate/service.go:84`, `repo/src/backend/internal/candidate/service.go:104`, `repo/src/backend/internal/compliance/service.go:72`, `repo/src/backend/internal/fee/service.go:34`

### 4.6 Aesthetics (frontend-only / full-stack tasks)
- **Conclusion: Cannot Confirm Statistically**
- **Rationale:** static code indicates English UI and feedback components, but visual quality/interaction consistency requires browser rendering.
- **Evidence:** `repo/src/frontend/views/LoginView.vue:4`, `repo/src/frontend/components/ConfirmModal.vue:2`, `repo/src/frontend/stores/uiStore.js:15`
- **Manual verification note:** UI layout, responsive behavior, hover/click states must be checked manually.

## 5. Issues / Suggestions (Severity-Rated)

### Blocker / High

1) **Severity: Blocker**  
**Title:** Cross-scope candidate merge/update possible via duplicate upsert on create/import  
**Conclusion:** Fail  
**Evidence:** `repo/src/backend/internal/candidate/service.go:92`, `repo/src/backend/internal/candidate/service.go:223`, `repo/src/backend/internal/candidate/repository.go:97`  
**Impact:** A user can create/import in allowed scope and silently merge/update an existing candidate from another scope if phone/ID matches, violating tenant isolation and data ownership.  
**Minimum actionable fix:** Scope-constrain duplicate lookup in create/import (or forbid merging when matched row is out-of-scope); add explicit ownership check before update path after duplicate detection.

2) **Severity: High**  
**Title:** Candidate update allows out-of-scope reassignment of scoped fields  
**Conclusion:** Fail  
**Evidence:** `repo/src/backend/internal/candidate/service.go:110`, `repo/src/backend/internal/candidate/service.go:117`, `repo/src/backend/internal/candidate/repository.go:57`  
**Impact:** Authorized user for one scope can move candidate row to any institution/department/team by update payload, bypassing secondary scope validation semantics.  
**Minimum actionable fix:** Validate `input.InstitutionID/DepartmentID/TeamID` against caller scope in update; optionally lock scope fields or require special permission for reassignment.

3) **Severity: High**  
**Title:** Qualification update allows out-of-scope reassignment  
**Conclusion:** Fail  
**Evidence:** `repo/src/backend/internal/compliance/service.go:78`, `repo/src/backend/internal/compliance/service.go:85`, `repo/src/backend/internal/compliance/repository.go:135`  
**Impact:** Scoped user can mutate qualification scope fields to unauthorized domains, weakening tenant isolation in compliance records.  
**Minimum actionable fix:** Enforce scope validation on incoming scope fields during update or disallow changing scope fields after create.

4) **Severity: High**  
**Title:** Fee update allows cross-scope reassignment through payload  
**Conclusion:** Fail  
**Evidence:** `repo/src/backend/internal/fee/service.go:35`, `repo/src/backend/internal/fee/repository.go:99`  
**Impact:** User with access to one fee can rewrite its scope fields, effectively moving records across scopes and undermining data-scope boundaries.  
**Minimum actionable fix:** Validate updated scope fields against caller scope or freeze scope identifiers for updates.

5) **Severity: High**  
**Title:** Frontend file upload sends unsupported entity type, breaking upload flow  
**Conclusion:** Fail  
**Evidence:** `repo/src/frontend/views/FilesView.vue:48`, `repo/src/backend/internal/fileplatform/service.go:665`, `repo/src/backend/internal/fileplatform/service.go:687`  
**Impact:** UI cannot complete core attachment/upload workflow as implemented; users get denied on upload init/complete path.  
**Minimum actionable fix:** Send valid supported reference (`candidate`/`qualification`/`case`) or allow a documented generic entity type end-to-end.

### Medium

6) **Severity: Medium**  
**Title:** Audit `source` length can be insufficient for non-repudiation detail  
**Conclusion:** Partial Fail  
**Evidence:** `repo/src/backend/internal/http/handler/request_source.go:11`, `repo/src/backend/internal/sql/schema.sql:133`  
**Impact:** `client_ip|route|request_id` can exceed 64 chars; source may truncate or fail insert, reducing traceability of required audit metadata.  
**Minimum actionable fix:** Expand `audit_logs.source` width (e.g., 255+) or store structured source fields.

7) **Severity: Medium**  
**Title:** Security tests are mostly unit/static and may miss real access-control regressions  
**Conclusion:** Partial Fail  
**Evidence:** `repo/src/backend/internal/candidate/service_scope_test.go:10`, `repo/src/backend/internal/compliance/service_scope_test.go:10`, `repo/src/backend/internal/fee/service_scope_test.go:9`  
**Impact:** Severe authorization flaws can still ship despite passing tests; current tests focus on helper/static assertions, not full repository-backed object-level cases.  
**Minimum actionable fix:** Add integration-style tests with real DB fixtures covering cross-scope duplicate merge/update attempts for candidate/compliance/fee.

## 6. Security Review Summary
- **Authentication entry points:** **Pass** — login/logout/me are wired with token validation and bcrypt comparison. Evidence: `repo/src/backend/internal/http/handler/auth_handler.go:28`, `repo/src/backend/internal/auth/service.go:50`
- **Route-level authorization:** **Pass** — protected routes enforce permission middleware. Evidence: `repo/src/backend/internal/app/app.go:101`, `repo/src/backend/internal/http/middleware/authz.go:55`
- **Object-level authorization:** **Fail** — object checks exist but are bypassed by scope-field reassignment and duplicate merge behavior. Evidence: `repo/src/backend/internal/candidate/service.go:110`, `repo/src/backend/internal/candidate/repository.go:97`, `repo/src/backend/internal/compliance/service.go:78`
- **Function-level authorization:** **Partial Pass** — handler-level permission checks are broad; function internals have gaps on update reassignment. Evidence: `repo/src/backend/internal/app/app.go:265`, `repo/src/backend/internal/fee/service.go:34`
- **Tenant / user data isolation:** **Fail** — cross-scope merge/reassignment vectors present. Evidence: `repo/src/backend/internal/candidate/service.go:92`, `repo/src/backend/internal/fee/repository.go:99`
- **Admin / internal / debug protection:** **Pass** — debug/role-change endpoints require explicit permissions. Evidence: `repo/src/backend/internal/app/app.go:110`, `repo/src/backend/internal/app/app.go:114`

## 7. Tests and Logging Review
- **Unit tests:** **Partial Pass** — tests exist for masking/config/matching/transitions and some scope checks, but miss high-risk object-level repository/service interactions. Evidence: `repo/src/backend/internal/security/masking_test.go:5`, `repo/src/backend/internal/caseflow/service_test.go:5`
- **API / integration tests:** **Partial Pass** — shell API test script covers basic 401/403/404/duplicate/logout and append-only trigger checks, but depends on runtime environment and does not cover discovered cross-scope merge/reassignment defects. Evidence: `repo/API_tests/run_api_tests.sh:83`, `repo/API_tests/run_api_tests.sh:118`, `repo/API_tests/run_api_tests.sh:154`
- **Logging categories / observability:** **Pass** — request and error logs include method/path/status/latency/request_id and response envelope includes request_id. Evidence: `repo/src/backend/internal/http/middleware/request_log.go:15`, `repo/src/backend/internal/http/response/response.go:5`
- **Sensitive-data leakage risk in logs/responses:** **Partial Pass** — list responses mask phone/ID fields; request logging does not print payloads. Residual risk around audit snapshot content requires manual spot-check of stored snapshots under real data. Evidence: `repo/src/backend/internal/candidate/service.go:412`, `repo/src/backend/internal/http/middleware/request_log.go:15`

## 8. Test Coverage Assessment (Static Audit)

### 8.1 Test Overview
- Unit tests exist under backend internal packages. Evidence: `repo/src/backend/internal/auth/service_test.go:1`, `repo/src/backend/internal/match/service_test.go:1`
- API tests exist as shell script. Evidence: `repo/API_tests/run_api_tests.sh:1`
- Test entry points documented and scripted. Evidence: `repo/README.md:105`, `repo/unit_tests/run_unit_tests.sh:13`, `repo/API_tests/run_api_tests.sh:59`
- Framework/tooling: Go `testing` package + bash/curl/mysql scripts.

### 8.2 Coverage Mapping Table

| Requirement / Risk Point | Mapped Test Case(s) | Key Assertion / Fixture / Mock | Coverage Assessment | Gap | Minimum Test Addition |
|---|---|---|---|---|---|
| Password policy (>=8) + auth behavior | `repo/API_tests/run_api_tests.sh:74` | Expects `400` on short password | basically covered | No direct unit test for `Login` password length branch | Add `auth.Service.Login` unit test with repo stub for short password |
| Logout invalidation | `repo/API_tests/run_api_tests.sh:171` | Expects `401` after logout | basically covered | Runtime-only script; no isolated unit coverage for revoke resolution | Add auth repository/service tests for revoke+resolve flow |
| Route-level unauthorized/forbidden | `repo/src/backend/internal/http/middleware/authz_test.go:13`, `repo/API_tests/run_api_tests.sh:83` | `401` without context, `403` without permission | sufficient | Does not exercise every protected route | Add route table-driven authz smoke tests |
| Case duplicate submission within 5m | `repo/API_tests/run_api_tests.sh:118` | Expects `409` on same payload | basically covered | No DB-level unit test of fingerprint window logic | Add repository test around `SeenRecentFingerprintTx` with timestamps |
| Candidate/compliance/fee scope isolation for writes | `repo/src/backend/internal/candidate/service_scope_test.go:10`, `repo/src/backend/internal/compliance/service_scope_test.go:10`, `repo/src/backend/internal/fee/service_scope_test.go:9` | Simple in-scope/out-of-scope helpers | insufficient | Misses cross-scope duplicate merge and update reassignment defects | Add integration tests for create/import duplicate merge and update payload scope changes |
| Audit append-only | `repo/API_tests/run_api_tests.sh:154` | SQL update expected to fail on trigger | basically covered | No static migration verification in tests | Add migration/schema validation test for both update/delete triggers |
| Sensitive masking | `repo/src/backend/internal/security/masking_test.go:5` | Mask output format checks | sufficient | No handler-level response contract test | Add handler response test ensuring masked fields only |
| Upload reference authz | `repo/src/backend/internal/fileplatform/service_authz_test.go:9` | Shape + unsupported type checks | insufficient | No end-to-end file upload test with supported entity and ownership checks | Add DB-backed service tests for init/chunk/complete with scope/ownership |

### 8.3 Security Coverage Audit
- **authentication:** basically covered (API script + hash test), but mostly environment-dependent for full flow.
- **route authorization:** covered for representative cases; not exhaustive.
- **object-level authorization:** insufficient; current tests failed to catch real cross-scope mutation vulnerabilities.
- **tenant / data isolation:** insufficient; no tests for cross-scope duplicate merge or scope-reassignment mutation.
- **admin / internal protection:** partially covered; no dedicated tests for `/rbac/users/:id/roles` privilege escalation attempts.

### 8.4 Final Coverage Judgment
- **Partial Pass**
- Major risks covered: baseline auth failures, middleware guards, duplicate-case conflict, append-only trigger check.
- Major uncovered risks: object-level scope integrity on update/merge/import paths; tests can pass while severe multi-tenant isolation defects remain.

## 9. Final Notes
- This report is strictly static and evidence-based.
- Any runtime-dependent claim is marked as manual verification or cannot be confirmed statically.
- Root-cause security defects are prioritized over repeated symptoms.
