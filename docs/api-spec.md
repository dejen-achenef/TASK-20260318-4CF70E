# API Specification

## Overview

- Base URL: `/api/v1`
- Protocol: HTTP (offline intranet deployment)
- Auth: Bearer session token
- Backend: Go + Gin
- Database: MySQL
- Response language: English

## Common Rules

- All protected APIs require:
  - role permission check
  - data-scope check (institution/department/team, additive union)
- Sensitive fields:
  - encrypted at rest (`id_number`, `phone`)
  - desensitized in list responses
- Multi-step write operations must run in DB transactions with full rollback on failure.
- Case ID generation must happen in the same transaction as case creation.

## Standard Response

```json
{
  "code": "OK",
  "message": "success",
  "data": {},
  "request_id": "uuid"
}
```

Error:

```json
{
  "code": "FORBIDDEN_SCOPE",
  "message": "data scope denied",
  "details": {}
}
```

## Authentication

- `POST /auth/login`
  - body: `username`, `password`
  - validates min password policy and bcrypt hash
  - returns session token (8h expiry)
- `POST /auth/logout`
  - invalidates token
- `GET /auth/me`
  - returns masked user profile + `roles` + `effective_scope`

## RBAC and Scope

- `GET /rbac/menus`
  - returns visible menus for current user
- `GET /rbac/effective-scope`
  - returns merged institution/department/team scope (union model)
- `POST /rbac/users/{id}/roles`
  - auditable permission-change endpoint
  - requires `rbac:manage`
  - writes append-only audit record with before/after role diffs and request source

## Recruitment - Candidates

- `POST /candidates/import`
  - bulk import resumes from local files
  - validates schema, supports custom fields and tags
  - validates each row against caller data scope
  - atomic behavior: any invalid/out-of-scope row fails full batch commit
- `GET /candidates`
  - filters: keyword, skills, education, experience, updated_at
  - query:
    - `sort_by`: `updated_desc` (default) or `name_asc`
    - `page`: 1-based (default `1`)
    - `page_size`: default `10`, max `100`
  - returns desensitized list fields with pagination envelope:
    - `data.items`: candidate list
    - `data.pagination`: `{ page, page_size, total, total_pages }`
- `POST /candidates`
  - create candidate
- `PUT /candidates/{id}`
  - update candidate structured fields
- `POST /candidates/merge`
  - merge duplicates by phone or ID number
  - transactional; conflict rule: latest non-empty wins for mutable fields
  - writes merge audit with before/after diffs
- `GET /candidates/{id}`
  - returns full record by permission

## Recruitment Intelligence

- `POST /match/candidates`
  - input: position requirement
  - output: 0-100 score + explainable reasons
- `POST /match/positions`
  - input: candidate profile
  - output: ranked positions + score reasons
- `GET /recommend/candidates/{id}`
  - similar candidates
- `GET /recommend/positions/{id}`
  - similar positions

## Compliance

- `GET /qualifications`
- `POST /qualifications`
- `PUT /qualifications/{id}`
- `POST /qualifications/{id}/deactivate`
  - manual deactivation
- `GET /compliance/alerts`
  - includes red warning entries for <= 30 days before expiry
  - scoped users only receive scoped alert types (`qualification_expired`, `restriction_violation`)
  - global `restriction_rule_active` alerts are excluded from scoped alert responses
- `POST /restrictions/check`
  - validates prescription attachment and 7-day purchase limits
  - validates target client is inside caller scope before checks/writes
  - transactional enforcement

## Cases

- `POST /cases`
  - creates case with mandatory fields
  - blocks duplicate submission within 5 minutes by request fingerprint
  - generates case ID format: `YYYYMMDD-institution-6digit`
  - all in one transaction
- `GET /cases`
  - searchable ledger list with filters
- `GET /cases/{id}`
  - case details + processing timeline + attachments
- `POST /cases/{id}/assign`
  - assignment event
- `POST /cases/{id}/status`
  - FSM transition validation
- `POST /cases/{id}/records`
  - append processing record

## Files and Attachments

- `POST /files/upload/init`
  - create chunked upload session
  - validates linked entity reference shape and scope at init
- `POST /files/upload/chunk`
  - upload chunk
  - enforces upload ownership (`created_by == current user`)
- `POST /files/upload/complete`
  - finalize file, compute SHA256, deduplicate
  - enforces upload ownership and re-validates reference scope before writing file references
  - out-of-scope or non-owned session returns `403 AUTH_SCOPE_DENIED`
- `GET /files/{id}`
  - reads scoped file metadata (without internal storage path exposure)
- `POST /files/import`
  - JSON import restricted by caller scope; out-of-scope refs rejected (`403 AUTH_SCOPE_DENIED`)
- `GET /files/export`
  - JSON export restricted to caller scope only

## Fees

- `GET /fees`
  - list fees by caller scope
- `POST /fees`
  - create fee entry (audited before/after snapshot)
- `PUT /fees/{id}`
  - update fee entry (audited before/after snapshot)
  - object-level authorization is based on the stored fee row (resolved by ID), not request payload scope fields
  - out-of-scope target fee returns `403 AUTH_SCOPE_DENIED`

## Audit Logs

- `GET /audit-logs`
  - filter by operator, module, action, time range
- `GET /audit-logs/export`
  - export logs
- append-only policy:
  - no update/delete audit APIs
  - records include operator, time, request source metadata, before/after
