# System Design

## 1. Goal and Scope

Build an offline intranet platform for pharmaceutical compliance and talent operations with four primary roles:

- business specialist
- compliance administrator
- recruitment specialist
- system administrator

The system must provide:

- RBAC + institution/department/team data scope
- recruitment management and intelligence
- compliance qualification and medication restriction control
- case ledger lifecycle management
- secure file handling and immutable auditability

## 2. Technical Architecture

- Frontend: Vue.js (English UI)
- Backend: Go + Gin (local REST APIs)
- Database: MySQL
- File storage: local file system + temporary offline upload area
- Deployment: offline intranet (no external cloud dependency)

Logical layers:

1. UI layer (Vue pages + components)
2. API layer (Gin controllers + validation)
3. Service layer (business rules, scoring, workflow)
4. Data layer (MySQL repositories + transactions)
5. File layer (chunk upload, SHA256 dedup, import/export)
6. Audit layer (append-only operation logs)

## 3. Access Control and Security Model

### RBAC and Scope

- Menu visibility and API access are role-based.
- API authorization is two-stage:
  - role capability validation
  - data-scope validation
- Scope model is additive union when multiple grants exist.
- Upload and mutation flows require object-level authorization against persisted target rows/session ownership, not only request payload values.

### Authentication

- Local username/password login.
- Password hashes use bcrypt.
- Password policy: minimum 8 characters.
- Session token validity: 8 hours.
- Logout invalidates token immediately.

### Sensitive Data Protection

- Encrypt sensitive fields at rest (`id_number`, `phone`).
- Return masked/desensitized values in list APIs.
- Use secure lookup indexes for searchable equality checks.

## 4. Core Business Modules

### Recruitment

- Bulk resume import.
- Structured profile fields + custom fields + tags.
- Duplicate detection by phone or ID number.
- Merge strategy:
  - mutable fields -> latest non-empty wins
  - immutable identifiers -> earliest verified value
- Intelligent search with filters/sort.
- 0-100 match scoring with explainable reasons.
- Similar candidate/position recommendation.

### Compliance

- Client/supplier qualification profiles.
- Expiry reminder (red highlight 30 days before expiry).
- Auto deactivation at expiry.
- Controlled/prescription medication restrictions:
  - prescription attachment required
  - one purchase per 7 days per client
- Rule checks at transaction time + scheduled reconciliation.

### Case Ledger

- Case number format: `YYYYMMDD-institution-6digit`.
- Mandatory fields enforced.
- Duplicate blocking within 5 minutes by request fingerprint.
- Assignment + processing records + attachment archiving.
- FSM-based status transition control.
- Searchable case ledger.

### File and Audit Backbone

- File whitelist validation.
- Resumable chunk upload.
- Upload sessions are owner-bound (`created_by`) and validated for both chunk and completion requests.
- File reference linkage (`candidate`/`qualification`/`case`) is scope-validated at upload init and re-validated at complete.
- SHA256 deduplication with global file index.
- JSON import/export for offline operations.
- Audit logs are append-only, searchable, exportable.
- Audit captures operator, time, source, and before/after diffs.

## 5. Transaction and Consistency Rules

All multi-step data modification and rule-enforcement operations must run in DB transactions with full rollback on failure.

Mandatory transactional scenarios:

- candidate merge
- compliance restriction enforcement and state updates
- case creation + case ID generation (same transaction)
- multi-table writes that include audit records

If any step fails, no partial updates are committed.

## 6. Suggested Core Tables

- `users`, `roles`, `user_roles`
- `permissions`, `role_permissions`
- `data_scopes`, `user_scopes`
- `candidates`, `candidate_custom_fields`, `candidate_tags`
- `positions`, `match_results` (optional cache)
- `qualifications`, `qualification_alerts`, `purchase_restrictions`
- `cases`, `case_records`, `case_status_history`
- `attachments`, `file_index`, `upload_sessions`
- `audit_logs`
- `sessions`

## 7. Background Jobs

- Daily qualification expiry scan and state update.
- Compliance reminder generation.
- Cleanup of expired upload sessions.

All jobs must preserve auditability and avoid violating scope/security rules.

## 8. Non-Functional Requirements

- Clear UI feedback and secondary confirmations for key operations.
- Deterministic business rule execution.
- Full audit trail and non-repudiation for critical changes.
- Offline reliability and recoverability for file uploads.

## 9. Delivery Sequence (High-Level)

1. RBAC, data scope, auth/session, encryption foundation
2. Recruitment CRUD/import/merge
3. Recruitment search/match/recommendation
4. Compliance profiles and restriction engine
5. Case ledger workflow and numbering
6. File upload/import/export and dedup
7. Audit hardening and integration testing
