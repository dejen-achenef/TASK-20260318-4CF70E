package compliance

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type qualificationRow struct {
	ID            int64
	EntityType    string
	EntityID      int64
	CertificateNo string
	Status        string
	ValidFrom     time.Time
	ValidTo       time.Time
	InstitutionID int64
	DepartmentID  int64
	TeamID        int64
}

type medicationRule struct {
	ID                   int64
	Name                 string
	PrescriptionRequired bool
	OnePurchasePer7d     bool
}

type Repository struct {
	db *sql.DB
}

const listAlertsByScopeSQL = `
		SELECT ca.alert_type, ca.entity_id, ca.message, ca.severity, ca.highlight
		FROM compliance_alerts ca
		LEFT JOIN qualifications q
		  ON (ca.alert_type='qualification_expired' AND q.id = ca.entity_id)
		LEFT JOIN medication_purchase_history mph
		  ON (ca.alert_type='restriction_violation' AND mph.client_id = ca.entity_id)
		WHERE
		  (ca.alert_type='qualification_expired' AND (
			q.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR q.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR q.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  ))
		  OR
		  (ca.alert_type='restriction_violation' AND EXISTS (
			SELECT 1 FROM qualifications q2
			WHERE q2.entity_id = ca.entity_id AND q2.entity_type = 'client' AND (
			  q2.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			  OR q2.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			  OR q2.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
			)
		  ))
		ORDER BY ca.updated_at DESC, ca.id DESC`

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) BeginTx(ctx context.Context) (*sql.Tx, error) { return r.db.BeginTx(ctx, nil) }

func (r *Repository) ListQualificationsByScope(ctx context.Context, scope rbac.EffectiveScope) ([]qualificationRow, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, entity_type, entity_id, certificate_no, status, valid_from, valid_to, institution_id, department_id, team_id
		FROM qualifications
		WHERE (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		)
		ORDER BY valid_to ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []qualificationRow
	for rows.Next() {
		var q qualificationRow
		if err := rows.Scan(&q.ID, &q.EntityType, &q.EntityID, &q.CertificateNo, &q.Status, &q.ValidFrom, &q.ValidTo, &q.InstitutionID, &q.DepartmentID, &q.TeamID); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repository) CreateQualificationTx(ctx context.Context, tx *sql.Tx, q qualificationRow, actorID int64, requestSource string) (int64, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO qualifications(entity_type, entity_id, certificate_no, status, valid_from, valid_to, institution_id, department_id, team_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
		q.EntityType, q.EntityID, q.CertificateNo, q.Status, q.ValidFrom, q.ValidTo, q.InstitutionID, q.DepartmentID, q.TeamID,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if err := r.InsertHistoryTx(ctx, tx, id, "create", nil, q.Status, actorID, "qualification created"); err != nil {
		return 0, err
	}
	afterJSON, _ := json.Marshal(qualificationAuditSnapshot(q))
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('qualification', ?, 'qualification_create', ?, NULL, ?, ?, NOW())`,
		id, requestSource, string(afterJSON), actorID)
	return id, nil
}

func (r *Repository) UpdateQualificationTx(ctx context.Context, tx *sql.Tx, id int64, q qualificationRow, actorID int64, requestSource string) error {
	var prev qualificationRow
	_ = tx.QueryRowContext(ctx, `
		SELECT id, entity_type, entity_id, certificate_no, status, valid_from, valid_to, institution_id, department_id, team_id
		FROM qualifications WHERE id = ?`, id).
		Scan(&prev.ID, &prev.EntityType, &prev.EntityID, &prev.CertificateNo, &prev.Status, &prev.ValidFrom, &prev.ValidTo, &prev.InstitutionID, &prev.DepartmentID, &prev.TeamID)
	if _, err := tx.ExecContext(ctx, `
		UPDATE qualifications
		SET entity_type=?, entity_id=?, certificate_no=?, status=?, valid_from=?, valid_to=?, institution_id=?, department_id=?, team_id=?, updated_at=NOW()
		WHERE id=?`,
		q.EntityType, q.EntityID, q.CertificateNo, q.Status, q.ValidFrom, q.ValidTo, q.InstitutionID, q.DepartmentID, q.TeamID, id,
	); err != nil {
		return err
	}
	if err := r.InsertHistoryTx(ctx, tx, id, "update", prev.Status, q.Status, actorID, "qualification updated"); err != nil {
		return err
	}
	beforeJSON, _ := json.Marshal(qualificationAuditSnapshot(prev))
	afterJSON, _ := json.Marshal(qualificationAuditSnapshot(q))
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('qualification', ?, 'qualification_update', ?, ?, ?, ?, NOW())`,
		id, requestSource, string(beforeJSON), string(afterJSON), actorID)
	return nil
}

func (r *Repository) DeactivateQualificationTx(ctx context.Context, tx *sql.Tx, id int64, reason string, actorID int64, requestSource string) error {
	var prev qualificationRow
	_ = tx.QueryRowContext(ctx, `
		SELECT id, entity_type, entity_id, certificate_no, status, valid_from, valid_to, institution_id, department_id, team_id
		FROM qualifications WHERE id = ?`, id).
		Scan(&prev.ID, &prev.EntityType, &prev.EntityID, &prev.CertificateNo, &prev.Status, &prev.ValidFrom, &prev.ValidTo, &prev.InstitutionID, &prev.DepartmentID, &prev.TeamID)
	if _, err := tx.ExecContext(ctx, "UPDATE qualifications SET status='deactivated', updated_at=NOW() WHERE id=?", id); err != nil {
		return err
	}
	if err := r.InsertHistoryTx(ctx, tx, id, "deactivate", prev.Status, string(StatusDeactivated), actorID, reason); err != nil {
		return err
	}
	after := prev
	after.Status = string(StatusDeactivated)
	beforeJSON, _ := json.Marshal(qualificationAuditSnapshot(prev))
	afterJSON, _ := json.Marshal(qualificationAuditSnapshot(after))
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('qualification', ?, 'qualification_deactivate', ?, ?, ?, ?, NOW())`,
		id, requestSource, string(beforeJSON), string(afterJSON), actorID)
	return nil
}

func qualificationAuditSnapshot(q qualificationRow) map[string]interface{} {
	return map[string]interface{}{
		"entity_type":    q.EntityType,
		"entity_id":      q.EntityID,
		"certificate_no": q.CertificateNo,
		"status":         q.Status,
		"valid_from":     q.ValidFrom,
		"valid_to":       q.ValidTo,
		"institution_id": q.InstitutionID,
		"department_id":  q.DepartmentID,
		"team_id":        q.TeamID,
	}
}

func (r *Repository) InsertHistoryTx(ctx context.Context, tx *sql.Tx, qualificationID int64, action string, fromStatus interface{}, toStatus string, actorID int64, reason string) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO qualification_history(qualification_id, action, from_status, to_status, reason, actor_user_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())`,
		qualificationID, action, fromStatus, toStatus, reason, actorID,
	)
	return err
}

func (r *Repository) ResolveMedicationRule(ctx context.Context, medicationID int64) (*medicationRule, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, name, prescription_required, one_purchase_per_7d FROM medication_restrictions WHERE id=?", medicationID)
	var m medicationRule
	if err := row.Scan(&m.ID, &m.Name, &m.PrescriptionRequired, &m.OnePurchasePer7d); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) CountRecentPurchasesTx(ctx context.Context, tx *sql.Tx, clientID, medicationID int64, purchasedAt time.Time) (int, error) {
	from := purchasedAt.AddDate(0, 0, -7)
	var count int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM medication_purchase_history
		WHERE client_id=? AND medication_id=? AND purchased_at >= ? AND purchased_at <= ?`,
		clientID, medicationID, from, purchasedAt,
	).Scan(&count)
	return count, err
}

func (r *Repository) LogRestrictionCheckTx(ctx context.Context, tx *sql.Tx, req RestrictionCheckRequest, result RestrictionCheckResult, actorID int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO compliance_restriction_logs(client_id, medication_id, purchased_at, allowed, reasons, actor_user_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())`,
		req.ClientID, req.MedicationID, req.PurchasedAt, result.Allowed, joinReasons(result.Reasons), actorID,
	)
	return err
}

func (r *Repository) InsertPurchaseTx(ctx context.Context, tx *sql.Tx, req RestrictionCheckRequest) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO medication_purchase_history(client_id, medication_id, purchased_at, prescription_attachment, created_at)
		VALUES (?, ?, ?, ?, NOW())`,
		req.ClientID, req.MedicationID, req.PurchasedAt, req.PrescriptionAttachment,
	)
	return err
}

func (r *Repository) UpsertAlertTx(ctx context.Context, tx *sql.Tx, alert Alert) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO compliance_alerts(alert_type, entity_id, message, severity, highlight, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE message=VALUES(message), severity=VALUES(severity), highlight=VALUES(highlight), updated_at=NOW()`,
		alert.Type, alert.EntityID, alert.Message, alert.Severity, alert.Highlight,
	)
	return err
}

func (r *Repository) ListAlerts(ctx context.Context) ([]Alert, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT alert_type, entity_id, message, severity, highlight FROM compliance_alerts ORDER BY updated_at DESC, id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Alert
	for rows.Next() {
		var a Alert
		if err := rows.Scan(&a.Type, &a.EntityID, &a.Message, &a.Severity, &a.Highlight); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, nil
}

func (r *Repository) ListAlertsByScope(ctx context.Context, scope rbac.EffectiveScope) ([]Alert, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, listAlertsByScopeSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Alert
	for rows.Next() {
		var a Alert
		if err := rows.Scan(&a.Type, &a.EntityID, &a.Message, &a.Severity, &a.Highlight); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repository) QualificationInScope(ctx context.Context, tx *sql.Tx, id int64, scope rbac.EffectiveScope) (bool, error) {
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return false, err
	}
	var count int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM qualifications
		WHERE id=? AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		)`, id).Scan(&count)
	return count > 0, err
}

func (r *Repository) AutoDeactivateExpiredTx(ctx context.Context, tx *sql.Tx, now time.Time) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id FROM qualifications WHERE status <> 'deactivated' AND valid_to < ?", now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, "UPDATE qualifications SET status='deactivated', updated_at=NOW() WHERE id=?", id); err != nil {
			return nil, err
		}
		if err := r.InsertHistoryTx(ctx, tx, id, "auto_deactivate", nil, string(StatusDeactivated), 0, "expired qualification auto-deactivated"); err != nil {
			return nil, err
		}
	}
	return ids, nil
}

func (r *Repository) ListRestrictionRules(ctx context.Context) ([]medicationRule, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name, prescription_required, one_purchase_per_7d FROM medication_restrictions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []medicationRule
	for rows.Next() {
		var m medicationRule
		if err := rows.Scan(&m.ID, &m.Name, &m.PrescriptionRequired, &m.OnePurchasePer7d); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func (r *Repository) ReconcileRestrictionViolationsTx(ctx context.Context, tx *sql.Tx, now time.Time) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT p.id, p.client_id, p.medication_id, p.purchased_at, IFNULL(p.prescription_attachment, ''), m.prescription_required, m.one_purchase_per_7d
		FROM medication_purchase_history p
		INNER JOIN medication_restrictions m ON m.id = p.medication_id
		WHERE p.purchased_at >= ?`, now.AddDate(0, 0, -8))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var purchaseID, clientID, medicationID int64
		var purchasedAt time.Time
		var attachment string
		var prescriptionRequired, onePer7d bool
		if err := rows.Scan(&purchaseID, &clientID, &medicationID, &purchasedAt, &attachment, &prescriptionRequired, &onePer7d); err != nil {
			return err
		}

		var reasons []string
		if prescriptionRequired && attachment == "" {
			reasons = append(reasons, "missing prescription attachment")
		}
		if onePer7d {
			from := purchasedAt.AddDate(0, 0, -7)
			var count int
			if err := tx.QueryRowContext(ctx, `
				SELECT COUNT(1) FROM medication_purchase_history
				WHERE client_id=? AND medication_id=? AND purchased_at >= ? AND purchased_at < ?`,
				clientID, medicationID, from, purchasedAt,
			).Scan(&count); err != nil {
				return err
			}
			if count > 0 {
				reasons = append(reasons, "purchase frequency exceeds 1 per 7 days")
			}
		}
		if len(reasons) == 0 {
			continue
		}

		_, err := tx.ExecContext(ctx, `
			INSERT INTO compliance_restriction_logs(client_id, medication_id, purchased_at, allowed, reasons, actor_user_id, created_at)
			VALUES (?, ?, ?, FALSE, ?, 0, NOW())`,
			clientID, medicationID, purchasedAt, joinReasons(reasons),
		)
		if err != nil {
			return err
		}
		if err := r.UpsertAlertTx(ctx, tx, Alert{
			Type:      "restriction_violation",
			EntityID:  clientID,
			Message:   fmt.Sprintf("client %d medication %d: %s", clientID, medicationID, joinReasons(reasons)),
			Severity:  "high",
			Highlight: "red",
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) ClientInScopeTx(ctx context.Context, tx *sql.Tx, clientID int64, scope rbac.EffectiveScope) (bool, error) {
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return false, err
	}
	var count int
	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM qualifications
		WHERE entity_type='client' AND entity_id=? AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		)`, clientID).Scan(&count)
	return count > 0, err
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

func joinReasons(reasons []string) string {
	if len(reasons) == 0 {
		return ""
	}
	result := reasons[0]
	for i := 1; i < len(reasons); i++ {
		result += "; " + reasons[i]
	}
	return result
}
