package fee

import (
	"context"
	"database/sql"
	"encoding/json"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) GetByID(ctx context.Context, id int64) (*Fee, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, institution_id, department_id, team_id, fee_type, amount, currency, IFNULL(note,''), DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ'), DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM fees WHERE id=?`, id)
	var fee Fee
	if err := row.Scan(&fee.ID, &fee.InstitutionID, &fee.DepartmentID, &fee.TeamID, &fee.FeeType, &fee.Amount, &fee.Currency, &fee.Note, &fee.CreatedAt, &fee.UpdatedAt); err != nil {
		return nil, err
	}
	return &fee, nil
}

func (r *Repository) ListByScope(ctx context.Context, scope rbac.EffectiveScope) ([]Fee, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, institution_id, department_id, team_id, fee_type, amount, currency, IFNULL(note,''), DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ'), DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM fees
		WHERE institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		   OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		   OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Fee{}
	for rows.Next() {
		var it Fee
		if err := rows.Scan(&it.ID, &it.InstitutionID, &it.DepartmentID, &it.TeamID, &it.FeeType, &it.Amount, &it.Currency, &it.Note, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repository) Create(ctx context.Context, input FeeInput, actorID int64, requestSource string) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO fees(institution_id, department_id, team_id, fee_type, amount, currency, note, created_by, updated_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
		input.InstitutionID, input.DepartmentID, input.TeamID, input.FeeType, input.Amount, input.Currency, input.Note, actorID, actorID)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	after, _ := json.Marshal(input)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('fee', ?, 'fee_create', ?, NULL, ?, ?, NOW())`, id, requestSource, string(after), actorID)
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repository) Update(ctx context.Context, id int64, input FeeInput, actorID int64, requestSource string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var before FeeInput
	if err := tx.QueryRowContext(ctx, `SELECT institution_id, department_id, team_id, fee_type, amount, currency, IFNULL(note,'') FROM fees WHERE id=?`,
		id).Scan(&before.InstitutionID, &before.DepartmentID, &before.TeamID, &before.FeeType, &before.Amount, &before.Currency, &before.Note); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE fees SET institution_id=?, department_id=?, team_id=?, fee_type=?, amount=?, currency=?, note=?, updated_by=?, updated_at=NOW() WHERE id=?`,
		input.InstitutionID, input.DepartmentID, input.TeamID, input.FeeType, input.Amount, input.Currency, input.Note, actorID, id); err != nil {
		return err
	}
	beforeJSON, _ := json.Marshal(before)
	afterJSON, _ := json.Marshal(input)
	_, _ = tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('fee', ?, 'fee_update', ?, ?, ?, ?, NOW())`, id, requestSource, string(beforeJSON), string(afterJSON), actorID)
	return tx.Commit()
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

