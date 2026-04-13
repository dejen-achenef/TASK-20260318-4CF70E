package caseflow

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }
func (r *Repository) BeginTx(ctx context.Context) (*sql.Tx, error) { return r.db.BeginTx(ctx, nil) }

func normalizeText(in string) string {
	parts := strings.Fields(strings.ToLower(strings.TrimSpace(in)))
	return strings.Join(parts, " ")
}

func BuildFingerprint(in CaseCreateInput) string {
	payload := fmt.Sprintf("%d|%d|%d|%s|%s|%d|%s",
		in.InstitutionID,
		in.DepartmentID,
		in.TeamID,
		normalizeText(in.Title),
		normalizeText(in.Description),
		in.ReporterID,
		normalizeText(in.ReporterName),
	)
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}

func resolveClaimedCasePK(casePK sql.NullInt64) (int64, bool) {
	if !casePK.Valid || casePK.Int64 == 0 {
		return 0, true
	}
	return casePK.Int64, false
}

func withinRollingFiveMinuteWindow(lastSeen, now time.Time) bool {
	return !lastSeen.Before(now.UTC().Add(-5 * time.Minute))
}

func (r *Repository) ClaimFingerprintTx(ctx context.Context, tx *sql.Tx, fp string, now time.Time) (bool, int64, bool, error) {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO case_request_fingerprints(fingerprint, case_pk, last_seen_at, created_at)
		VALUES (?, NULL, ?, NOW())`, fp, now.UTC())
	if err == nil {
		return true, 0, false, nil
	}
	if !isDuplicateKeyErr(err) {
		return false, 0, false, err
	}
	var casePK sql.NullInt64
	var lastSeen time.Time
	if err := tx.QueryRowContext(ctx, `
		SELECT case_pk, last_seen_at
		FROM case_request_fingerprints
		WHERE fingerprint = ?
		FOR UPDATE`, fp).Scan(&casePK, &lastSeen); err != nil {
		if err == sql.ErrNoRows {
			return false, 0, true, nil
		}
		return false, 0, false, err
	}
	if casePK.Valid && !withinRollingFiveMinuteWindow(lastSeen, now) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE case_request_fingerprints
			SET case_pk = NULL, last_seen_at = ?, created_at = NOW()
			WHERE fingerprint = ?`, now.UTC(), fp); err != nil {
			return false, 0, false, err
		}
		return true, 0, false, nil
	}
	caseID, inProgress := resolveClaimedCasePK(casePK)
	return false, caseID, inProgress, nil
}

func isDuplicateKeyErr(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "duplicate")
}

func (r *Repository) BindFingerprintCaseTx(ctx context.Context, tx *sql.Tx, fp string, now time.Time, casePK int64) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE case_request_fingerprints
		SET case_pk = ?, last_seen_at = ?, created_at = NOW()
		WHERE fingerprint = ?`, casePK, now.UTC(), fp)
	return err
}

func (r *Repository) SeenRecentFingerprintTx(ctx context.Context, tx *sql.Tx, fp string, now time.Time) (bool, int64, error) {
	var caseID int64
	err := tx.QueryRowContext(ctx, `
		SELECT case_pk FROM case_request_fingerprints
		WHERE fingerprint = ? AND created_at >= ?
		ORDER BY id DESC LIMIT 1`, fp, now.Add(-5*time.Minute)).Scan(&caseID)
	if err == sql.ErrNoRows {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}
	return true, caseID, nil
}

func (r *Repository) NextDailySerialTx(ctx context.Context, tx *sql.Tx, institutionID int64, day string) (int64, error) {
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO case_daily_counters(counter_date, institution_id, serial)
		VALUES (?, ?, 1)
		ON DUPLICATE KEY UPDATE serial = LAST_INSERT_ID(serial + 1)`, day, institutionID); err != nil {
		return 0, err
	}
	var serial int64
	if err := tx.QueryRowContext(ctx, "SELECT LAST_INSERT_ID()").Scan(&serial); err != nil {
		return 0, err
	}
	if serial == 0 {
		if err := tx.QueryRowContext(ctx, "SELECT serial FROM case_daily_counters WHERE counter_date=? AND institution_id=?", day, institutionID).Scan(&serial); err != nil {
			return 0, err
		}
	}
	return serial, nil
}

func (r *Repository) CreateCaseTx(ctx context.Context, tx *sql.Tx, caseCode string, in CaseCreateInput) (int64, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO case_ledger(case_id, institution_id, department_id, team_id, title, description, reporter_id, reporter_name, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'new', NOW(), NOW())`,
		caseCode, in.InstitutionID, in.DepartmentID, in.TeamID, in.Title, in.Description, in.ReporterID, in.ReporterName)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) SaveFingerprintTx(ctx context.Context, tx *sql.Tx, fp string, casePK int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO case_request_fingerprints(fingerprint, case_pk, created_at) VALUES (?, ?, NOW())", fp, casePK)
	return err
}

func (r *Repository) AddStatusHistoryTx(ctx context.Context, tx *sql.Tx, casePK int64, fromStatus, toStatus, reason string, actorID int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO case_status_history(case_pk, from_status, to_status, reason, actor_user_id, created_at)
		VALUES (?, ?, ?, ?, ?, NOW())`, casePK, fromStatus, toStatus, reason, actorID)
	return err
}

func (r *Repository) AddTimelineTx(ctx context.Context, tx *sql.Tx, casePK int64, eventType, detail string, actorID int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO case_timeline(case_pk, event_type, detail, actor_user_id, created_at)
		VALUES (?, ?, ?, ?, NOW())`, casePK, eventType, detail, actorID)
	return err
}

func (r *Repository) GetCaseStatusTx(ctx context.Context, tx *sql.Tx, casePK int64) (string, error) {
	var status string
	err := tx.QueryRowContext(ctx, "SELECT status FROM case_ledger WHERE id=?", casePK).Scan(&status)
	return status, err
}

func (r *Repository) UpdateCaseStatusTx(ctx context.Context, tx *sql.Tx, casePK int64, status string) error {
	_, err := tx.ExecContext(ctx, "UPDATE case_ledger SET status=?, updated_at=NOW() WHERE id=?", status, casePK)
	return err
}

func (r *Repository) AddAssignmentTx(ctx context.Context, tx *sql.Tx, casePK int64, in CaseAssignInput, actorID int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO case_assignments(case_pk, assignee_user_id, assignee_name, note, assigned_by, created_at)
		VALUES (?, ?, ?, ?, ?, NOW())`, casePK, in.AssigneeUserID, in.AssigneeName, in.Note, actorID)
	return err
}

func (r *Repository) AddRecordTx(ctx context.Context, tx *sql.Tx, casePK int64, in CaseRecordInput, actorID int64) error {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO case_records(case_pk, record_type, note, created_by, created_at)
		VALUES (?, ?, ?, ?, NOW())`, casePK, in.RecordType, in.Note, actorID)
	if err != nil {
		return err
	}
	recordID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if in.AttachmentFileID > 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO case_attachments(case_pk, record_id, file_id, archived_at)
			VALUES (?, ?, ?, NOW())`, casePK, recordID, in.AttachmentFileID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) HasFileReferenceForCaseTx(ctx context.Context, tx *sql.Tx, casePK, fileID int64, actorID int64) (bool, error) {
	var count int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM file_objects fo
		INNER JOIN file_references fr ON fr.file_id = fo.id
		INNER JOIN case_ledger cl ON cl.id = fr.entity_id
		WHERE fo.id = ?
		  AND fo.created_by = ?
		  AND fr.entity_type = 'case'
		  AND fr.entity_id = ?
		  AND (
			cl.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR cl.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR cl.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  )`, fileID, actorID, casePK).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) WriteAuditTx(ctx context.Context, tx *sql.Tx, entityID int64, action, source string, before, after, reason interface{}, actorID int64) error {
	beforeJSON, _ := json.Marshal(before)
	afterJSON, _ := json.Marshal(after)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('case', ?, ?, ?, ?, ?, ?, NOW())`, entityID, action, source, string(beforeJSON), string(afterJSON), actorID)
	_ = reason
	return err
}

func (r *Repository) ListByScope(ctx context.Context, scope rbac.EffectiveScope, q CaseSearchQuery) ([]CaseLedgerItem, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, case_id, institution_id, department_id, team_id, title, IFNULL(description,''), status,
		DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ'), DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM case_ledger
		WHERE
		  (?='' OR status = ?)
		  AND (?=0 OR institution_id=?)
		  AND (?='' OR case_id LIKE CONCAT('%', ?, '%') OR title LIKE CONCAT('%', ?, '%') OR description LIKE CONCAT('%', ?, '%'))
		  AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  )
		ORDER BY created_at DESC, id DESC`,
		q.Status, q.Status, q.InstitutionID, q.InstitutionID, q.Keyword, q.Keyword, q.Keyword, q.Keyword)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CaseLedgerItem
	for rows.Next() {
		var it CaseLedgerItem
		if err := rows.Scan(&it.ID, &it.CaseID, &it.InstitutionID, &it.DepartmentID, &it.TeamID, &it.Title, &it.Description, &it.Status, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repository) GetByIDScoped(ctx context.Context, scope rbac.EffectiveScope, id int64) (*CaseLedgerItem, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return nil, err
	}
	row := tx.QueryRowContext(ctx, `
		SELECT id, case_id, institution_id, department_id, team_id, title, IFNULL(description,''), status,
		DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ'), DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM case_ledger
		WHERE id=?
		  AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  )`, id)
	var it CaseLedgerItem
	if err := row.Scan(&it.ID, &it.CaseID, &it.InstitutionID, &it.DepartmentID, &it.TeamID, &it.Title, &it.Description, &it.Status, &it.CreatedAt, &it.UpdatedAt); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &it, nil
}

func (r *Repository) GetDetailByIDScoped(ctx context.Context, scope rbac.EffectiveScope, id int64) (*CaseDetail, error) {
	item, err := r.GetByIDScoped(ctx, scope, id)
	if err != nil {
		return nil, err
	}
	detail := &CaseDetail{CaseLedgerItem: *item}

	assignRows, err := r.db.QueryContext(ctx, `
		SELECT assignee_user_id, assignee_name, IFNULL(note,''), DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM case_assignments WHERE case_pk=? ORDER BY id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer assignRows.Close()
	for assignRows.Next() {
		var a CaseAssignment
		if err := assignRows.Scan(&a.AssigneeUserID, &a.AssigneeName, &a.Note, &a.CreatedAt); err != nil {
			return nil, err
		}
		detail.Assignments = append(detail.Assignments, a)
	}

	statusRows, err := r.db.QueryContext(ctx, `
		SELECT IFNULL(from_status,''), to_status, reason, DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM case_status_history WHERE case_pk=? ORDER BY id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer statusRows.Close()
	for statusRows.Next() {
		var h CaseStatusHistory
		if err := statusRows.Scan(&h.FromStatus, &h.ToStatus, &h.Reason, &h.CreatedAt); err != nil {
			return nil, err
		}
		detail.StatusHistory = append(detail.StatusHistory, h)
	}

	recordRows, err := r.db.QueryContext(ctx, `
		SELECT id, record_type, IFNULL(note,''), DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM case_records WHERE case_pk=? ORDER BY id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer recordRows.Close()
	for recordRows.Next() {
		var rec CaseRecord
		if err := recordRows.Scan(&rec.ID, &rec.RecordType, &rec.Note, &rec.CreatedAt); err != nil {
			return nil, err
		}
		detail.Records = append(detail.Records, rec)
	}

	attRows, err := r.db.QueryContext(ctx, `
		SELECT record_id, file_id, DATE_FORMAT(archived_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM case_attachments WHERE case_pk=? ORDER BY id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer attRows.Close()
	for attRows.Next() {
		var att CaseAttachment
		if err := attRows.Scan(&att.RecordID, &att.FileID, &att.ArchivedAt); err != nil {
			return nil, err
		}
		detail.Attachments = append(detail.Attachments, att)
	}

	tRows, err := r.db.QueryContext(ctx, `
		SELECT event_type, IFNULL(detail,''), DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM case_timeline WHERE case_pk=? ORDER BY id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer tRows.Close()
	for tRows.Next() {
		var evt CaseTimelineEvent
		if err := tRows.Scan(&evt.EventType, &evt.Detail, &evt.CreatedAt); err != nil {
			return nil, err
		}
		detail.Timeline = append(detail.Timeline, evt)
	}

	return detail, nil
}

func seedScopeFilter(ctx context.Context, tx *sql.Tx, scope rbac.EffectiveScope) error {
	if _, err := tx.ExecContext(ctx, "DROP TEMPORARY TABLE IF EXISTS user_scope_filter"); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "CREATE TEMPORARY TABLE user_scope_filter (scope_type VARCHAR(32), value_id BIGINT)"); err != nil {
		return err
	}
	for id := range scope.Institutions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('institution', ?)", id); err != nil {
			return err
		}
	}
	for id := range scope.Departments {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('department', ?)", id); err != nil {
			return err
		}
	}
	for id := range scope.Teams {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('team', ?)", id); err != nil {
			return err
		}
	}
	return nil
}
