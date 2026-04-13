# questions.md

## 1. Data Scope Precedence

**question:** The prompt requires data visibility by institution/department/team but does not define precedence when a user has multiple scope grants.

**assumption:** Data scope is additive, and the user can access the union of all explicitly assigned institution/department/team scopes.

**solution:** Implement scope resolution as a union-based policy in backend authorization middleware, with explicit scope filters applied to all list/query APIs.

---

## 2. RBAC and Scope Double Validation

**question:** The prompt states that APIs require secondary validation by role and data scope, but the exact validation order is not specified.

**assumption:** Role permission check is executed first, followed by data-scope filtering and ownership checks.

**solution:** Enforce two-step access control for every protected API: role capability validation, then scope-constrained query enforcement in service/repository layers.

---

## 3. Candidate Merge Conflict Strategy

**question:** Duplicate candidates are merged by phone number or ID number, but conflict handling for mismatched fields is not defined.

**assumption:** The latest non-empty value wins for mutable profile fields, while immutable identifiers retain the earliest verified value.

**solution:** Build deterministic merge rules with conflict logging and audit entries capturing before/after values for merged records.

---

## 4. Intelligent Match Scoring Method

**question:** A 0-100 explainable score is required, but scoring weights are not provided.

**assumption:** Skills, experience, and education contribute weighted sub-scores, and explanation text is generated from matched rule outcomes.

**solution:** Create a configurable scoring engine with weighted criteria and explanation templates such as matched skills count, experience fit, and education fit.

---

## 5. Qualification Expiration and Restriction Enforcement

**question:** The compliance side requires expiration reminders, auto-deactivation, prescription attachments, and 7-day purchase limits, but unified rule execution timing is not specified.

**assumption:** Compliance checks run on transaction requests plus scheduled daily reconciliation in server local timezone.

**solution:** Implement a centralized compliance rule engine that validates qualification status and purchase restrictions at write time, with scheduled jobs for proactive expiration state updates.

---

## 6. Case Lifecycle Integrity

**question:** Case handling requires unique numbering, mandatory fields, 5-minute duplicate blocking, assignment, records, and status transitions, but canonical workflow constraints are not fully defined.

**assumption:** Case IDs use daily per-institution serials, duplicate detection uses request fingerprinting, and status changes follow a finite state machine.

**solution:** Implement transaction-safe case number generation, mandatory field validators, fingerprint-based idempotency window, and state-machine-enforced transitions with full processing ledger entries.

---

## 7. Security Baseline for Authentication and Sensitive Data

**question:** The prompt requires bcrypt passwords, 8-hour sessions, role/scope secondary validation, encrypted sensitive fields, and list desensitization, but storage/search design is not explicitly defined.

**assumption:** Tokens are opaque server-side sessions in MySQL, and sensitive values use encrypted-at-rest storage plus separate secure indexes for lookup.

**solution:** Implement bcrypt auth, revocable token sessions, middleware-based role+scope checks, field-level encryption for ID/phone, hash-based searchable indexes, and masked output serializers for list endpoints.

---

## 8. File Handling and Immutable Audit Architecture

**question:** Import/export, attachment upload whitelist, SHA256 deduplication, chunked resume, and append-only auditable changes are required, but the shared storage and traceability model is not defined.

**assumption:** A unified file index serves all modules, and all resume/qualification/case/fee modifications produce immutable audit events with before/after diffs.

**solution:** Build a file service with whitelist validation, global SHA256 indexing, resumable upload sessions, and reference mapping; pair this with append-only audit tables and exportable filtered log queries for non-repudiation.
