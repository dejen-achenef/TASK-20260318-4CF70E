# Pharmaceutical Compliance and Talent Ops Platform

Offline-first intranet platform for pharmaceutical compliance, recruitment, case operations, file management, and immutable audit tracking.

## Architecture

- `src/frontend`: Vue + Vite UI (RBAC-aware routing/menu, module screens)
- `src/backend`: Go + Gin API (`/api/v1`) with handler/service/repository boundaries
- `MySQL`: transactional storage, scoped query filtering, append-only audit table
- `Docker Compose`: `frontend` + `backend` + `mysql` services

## Startup

All commands below are executed from the `repo` directory.

### Docker (recommended)

```bash
docker compose down -v
docker compose up -d --build
```

Default `docker compose up -d --build` also starts `test-runner`, which executes the full test suite in background.
Check test status with:

```bash
docker compose logs -f test-runner
docker compose ps test-runner
```

Access:
- Frontend: `http://localhost:5173`
- API: `http://localhost:8080/api/v1`

Default seed account:
- username: `admin`
- password: `password`

### Backend local run

```bash
cd src/backend
go run ./cmd/server
```

### Local full-stack run (non-Docker)

1) Initialize local MySQL:

```bash
mysql -uroot -proot -e "CREATE DATABASE IF NOT EXISTS pharma;"
mysql -uroot -proot pharma < src/backend/internal/sql/schema.sql
mysql -uroot -proot pharma < src/backend/internal/sql/seed.sql
```

2) Export backend environment variables:

```bash
export MYSQL_DSN="root:root@tcp(127.0.0.1:3306)/pharma?parseTime=true&multiStatements=true"
export FIELD_ENCRYPTION_KEY="change-me-32-bytes-minimum-key-1234"
export SECURE_INDEX_PEPPER="change-me-index-pepper"
export TOKEN_HASH_PEPPER="change-me-token-pepper"
export APP_ENV="dev"
```

3) Run backend:

```bash
cd src/backend
go run ./cmd/server
```

4) Run frontend:

```bash
npm install
npm run dev
```

5) Verify local endpoints:
- Frontend: `http://localhost:5173`
- API: `http://localhost:8080/api/v1`

## Database Schema and Seed

- Schema: `src/backend/internal/sql/schema.sql`
- Seed: `src/backend/internal/sql/seed.sql`
- Compose mounts both under MySQL init directory for first bootstrapping.
- For re-init, remove volume (`docker compose down -v`) and start again.

## Required Environment Variables

- `MYSQL_DSN` (backend DB connection)
- `FIELD_ENCRYPTION_KEY` (sensitive field encryption key)
- `SECURE_INDEX_PEPPER` (deterministic secure index pepper)
- `TOKEN_HASH_PEPPER` (session token hashing pepper)
- `APP_ENV` (`dev` or non-dev, e.g. `prod`)

Security policy:
- In non-dev `APP_ENV`, backend fails fast if encryption key/peppers are missing or weak/default.
- Never deploy production with placeholder `change-me-*` secrets.

## Security Design Notes

- **Authentication**: username/password login, bcrypt, token sessions, revocation on logout.
- **Authorization**: RBAC + effective data-scope union.
- **Object-level isolation**: ID-based mutations validate scope ownership server-side and return `403 AUTH_SCOPE_DENIED` when out of scope.
- **Scope reassignment hardening**:
  - candidate/qualification/fee updates require payload scope to remain within caller effective scope.
  - duplicate-collision candidate upserts (create/import) are denied when the matched existing row is outside caller scope.
- **File upload authorization-depth**:
  - upload init accepts either a complete linked reference (`candidate` / `qualification` / `case`) or a fully unlinked upload (all reference fields empty/zero).
  - upload init validates linked entity references against caller scope.
  - chunk and complete enforce upload session ownership (`file_upload_sessions.created_by == caller`).
  - upload complete re-validates entity scope before creating `file_references`.
  - upload complete enforces extension/MIME/signature/content consistency and rejects spoofed files.
  - unsupported/ambiguous entity references are rejected safely.
- **Case duplicate control**:
  - case create duplicate blocking is based on normalized business payload and enforced for 5-minute windows across all operators.
  - concurrent duplicate claim races are handled deterministically: in-progress claim rows (unbound `case_pk`) return duplicate conflict instead of internal errors.
- **Talent Matching menu**:
  - `/rbac/menus` exposes **Talent Matching** when the user has any of `match:candidates`, `match:positions`, `recommend:candidates`, or `recommend:positions`; the UI matches the same rule for navigation and action buttons.
- **Case attachment governance**:
  - case record attachments must reference governed files by `attachment_file_id` with valid case `file_references`; raw paths are not accepted.
- **Fee object-level authorization**:
  - fee update first resolves the target fee row by ID and authorizes against the stored row scope.
  - payload scope values are validated but never used as the authoritative auth source.
- **Scope enforcement for writes/imports**:
  - candidate create/import, qualification create, case create, restriction checks all enforce institution/department/team scope.
  - candidate import is atomic: any invalid/out-of-scope row fails the batch and commits nothing.
- **Scope-bound backups**:
  - `/files/export` only exports file references and objects linked to entities in caller scope.
  - `/files/import` rejects out-of-scope references with `403 AUTH_SCOPE_DENIED`.
- **Sensitive data protection**: encrypted-at-rest `phone`/`id_number`, deterministic secure indexes for exact lookup, masked list output.
- **Audit immutability**:
  - App layer has no update/delete audit path.
  - Backup import no longer accepts historical `audit_logs` injection/replay.
  - DB triggers block `UPDATE`/`DELETE` on `audit_logs` table.
- **Audit query/export scope coverage**:
  - `/audit-logs` and `/audit-logs/export` support scoped retrieval for `candidate`, `qualification`, `case`, `file`, `fee`, and `permission_change`.
  - `permission_change` visibility is scope-bound to the target user's assigned data scopes to avoid cross-scope leakage.

## Logging and Observability

- Request ID middleware emits `X-Request-ID`.
- Structured request/error logs include method/path/status/latency/request_id.
- Sensitive values (phone, ID number, secrets, tokens) are excluded from logs by design.
- Audit entries include operator, timestamp, structured before/after JSON snapshots, and request source metadata (`client_ip|route|request_id`) in `source`.

## Key APIs

- `GET /api/v1/auth/me`: returns masked user profile plus `roles`, `permissions` (effective permission codes), and `effective_scope`.
- `POST /api/v1/rbac/users/:id/roles`: auditable RBAC permission-change workflow (requires `rbac:manage`).
- `GET/POST/PUT /api/v1/fees`: fee domain CRUD with audited field-change tracking.
- UI: **Fees** (`/fees`) and **RBAC Administration** (`/rbac-admin`, requires `rbac:manage`) are available from the sidebar when authorized; client-side route guards use the same permission rules as the menu API.
- `GET /api/v1/candidates/`: server-side filtered pagination with stable ordering and pagination metadata.

## Tests

Compose-first (recommended):

```bash
docker compose up -d --build
```

Run only unit tests via Compose:

```bash
docker compose --profile test run --rm unit-tests
```

Run only API tests via Compose:

```bash
docker compose --profile test run --rm api-tests
```

Local helper scripts (optional):

```bash
./run_tests.sh
bash unit_tests/run_unit_tests.sh
bash API_tests/run_api_tests.sh
```

Current test scope includes:
- auth password/hash and session behavior
- scope/auth middleware paths
- case transition logic + duplicate submission API behavior
- sensitive masking/index utility behavior
- config fail-fast validation for non-dev weak secrets
- file upload reference validation and ownership guard helper coverage
- fee object-level scope helper coverage
- compliance alert query anti-leak coverage
- candidate pagination normalization coverage
- cross-token duplicate case blocking coverage in API tests
- governed case attachment positive/negative linkage coverage in API tests

## Known Limitations / Manual Verification Checklist

- Validate prod secret injection through deployment env (not hardcoded in compose defaults).
- Verify DB trigger protections exist in deployed DB after migration.
- Manually validate cross-tenant negative mutation calls return `403 AUTH_SCOPE_DENIED`.
- Validate compliance alerts only show scoped results for institution/department/team.
