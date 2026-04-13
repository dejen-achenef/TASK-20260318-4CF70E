package candidate

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type candidateRow struct {
	ID               int64
	Name             string
	PhoneEnc         string
	IDNumberEnc      string
	PhoneIdx         string
	IDNumberIdx      string
	Skills           string
	Education        string
	Experience       string
	InstitutionID    int64
	DepartmentID     int64
	TeamID           int64
	PhoneVerifiedAt  sql.NullTime
	IDVerifiedAt     sql.NullTime
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, row candidateRow) (int64, error) {
	res, err := tx.ExecContext(ctx, `
		INSERT INTO candidates
		(name, phone_enc, id_number_enc, phone_idx, id_number_idx, skills, education, experience, institution_id, department_id, team_id, phone_verified_at, id_number_verified_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
		row.Name, row.PhoneEnc, row.IDNumberEnc, row.PhoneIdx, row.IDNumberIdx, row.Skills, row.Education, row.Experience,
		row.InstitutionID, row.DepartmentID, row.TeamID, row.PhoneVerifiedAt, row.IDVerifiedAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, id int64, row candidateRow) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE candidates
		SET name=?, phone_enc=?, id_number_enc=?, phone_idx=?, id_number_idx=?, skills=?, education=?, experience=?, institution_id=?, department_id=?, team_id=?, phone_verified_at=?, id_number_verified_at=?, updated_at=NOW()
		WHERE id=?`,
		row.Name, row.PhoneEnc, row.IDNumberEnc, row.PhoneIdx, row.IDNumberIdx, row.Skills, row.Education, row.Experience,
		row.InstitutionID, row.DepartmentID, row.TeamID, row.PhoneVerifiedAt, row.IDVerifiedAt, id,
	)
	return err
}

func (r *Repository) UpsertCustomFieldsTx(ctx context.Context, tx *sql.Tx, candidateID int64, fields map[string]string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM candidate_custom_fields WHERE candidate_id=?", candidateID); err != nil {
		return err
	}
	for k, v := range fields {
		if _, err := tx.ExecContext(ctx, "INSERT INTO candidate_custom_fields(candidate_id, field_key, field_value) VALUES (?, ?, ?)", candidateID, k, v); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) UpsertTagsTx(ctx context.Context, tx *sql.Tx, candidateID int64, tags []string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM candidate_tags WHERE candidate_id=?", candidateID); err != nil {
		return err
	}
	for _, tag := range tags {
		if tag == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, "INSERT IGNORE INTO tags(name) VALUES (?)", tag); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO candidate_tags(candidate_id, tag_id)
			SELECT ?, id FROM tags WHERE name = ?`, candidateID, tag); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) FindDuplicateTx(ctx context.Context, tx *sql.Tx, phoneIdx, idIdx string) (*candidateRow, error) {
	row := tx.QueryRowContext(ctx, `
		SELECT id, name, IFNULL(phone_enc,''), IFNULL(id_number_enc,''), IFNULL(phone_idx,''), IFNULL(id_number_idx,''), IFNULL(skills,''), IFNULL(education,''), IFNULL(experience,''), institution_id, department_id, team_id, phone_verified_at, id_number_verified_at, created_at, updated_at
		FROM candidates
		WHERE deleted_at IS NULL AND ((? <> '' AND phone_idx = ?) OR (? <> '' AND id_number_idx = ?))
		ORDER BY created_at ASC
		LIMIT 1`, phoneIdx, phoneIdx, idIdx, idIdx)

	var out candidateRow
	if err := row.Scan(&out.ID, &out.Name, &out.PhoneEnc, &out.IDNumberEnc, &out.PhoneIdx, &out.IDNumberIdx, &out.Skills, &out.Education, &out.Experience, &out.InstitutionID, &out.DepartmentID, &out.TeamID, &out.PhoneVerifiedAt, &out.IDVerifiedAt, &out.CreatedAt, &out.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &out, nil
}

func (r *Repository) GetByIDTx(ctx context.Context, tx *sql.Tx, id int64) (*candidateRow, error) {
	row := tx.QueryRowContext(ctx, `
		SELECT id, name, IFNULL(phone_enc,''), IFNULL(id_number_enc,''), IFNULL(phone_idx,''), IFNULL(id_number_idx,''), IFNULL(skills,''), IFNULL(education,''), IFNULL(experience,''), institution_id, department_id, team_id, phone_verified_at, id_number_verified_at, created_at, updated_at
		FROM candidates WHERE id=? AND deleted_at IS NULL`, id)
	var out candidateRow
	if err := row.Scan(&out.ID, &out.Name, &out.PhoneEnc, &out.IDNumberEnc, &out.PhoneIdx, &out.IDNumberIdx, &out.Skills, &out.Education, &out.Experience, &out.InstitutionID, &out.DepartmentID, &out.TeamID, &out.PhoneVerifiedAt, &out.IDVerifiedAt, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *Repository) SoftDeleteTx(ctx context.Context, tx *sql.Tx, id int64) error {
	_, err := tx.ExecContext(ctx, "UPDATE candidates SET deleted_at=NOW(), updated_at=NOW() WHERE id=?", id)
	return err
}

func (r *Repository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *Repository) GetCustomFields(ctx context.Context, candidateID int64) (map[string]string, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT field_key, field_value FROM candidate_custom_fields WHERE candidate_id=?", candidateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

func (r *Repository) GetTags(ctx context.Context, candidateID int64) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.name FROM tags t
		INNER JOIN candidate_tags ct ON ct.tag_id = t.id
		WHERE ct.candidate_id=?`, candidateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tags = append(tags, name)
	}
	return tags, nil
}

func (r *Repository) ListByScope(ctx context.Context, scope rbac.EffectiveScope, q CandidateListQuery) ([]candidateRow, int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DROP TEMPORARY TABLE IF EXISTS user_scope_filter"); err != nil {
		return nil, 0, err
	}
	if _, err := tx.ExecContext(ctx, "CREATE TEMPORARY TABLE user_scope_filter (scope_type VARCHAR(32), value_id BIGINT)"); err != nil {
		return nil, 0, err
	}
	for id := range scope.Institutions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('institution', ?)", id); err != nil {
			return nil, 0, err
		}
	}
	for id := range scope.Departments {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('department', ?)", id); err != nil {
			return nil, 0, err
		}
	}
	for id := range scope.Teams {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('team', ?)", id); err != nil {
			return nil, 0, err
		}
	}

	orderExpr := "updated_at DESC, id DESC"
	if strings.EqualFold(q.SortBy, "name_asc") {
		orderExpr = "name ASC, id ASC"
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 10
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}
	offset := (q.Page - 1) * q.PageSize
	var total int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM candidates
		WHERE deleted_at IS NULL AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		)
		AND (?='' OR name LIKE CONCAT('%', ?, '%') OR skills LIKE CONCAT('%', ?, '%') OR education LIKE CONCAT('%', ?, '%'))
		AND (?='' OR skills LIKE CONCAT('%', ?, '%'))
		AND (?='' OR education LIKE CONCAT('%', ?, '%'))
		AND (?='' OR experience LIKE CONCAT('%', ?, '%'))
		AND (?='' OR DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ') >= ?)
		AND (?='' OR DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ') <= ?)`,
		q.Keyword, q.Keyword, q.Keyword, q.Keyword,
		q.Skills, q.Skills,
		q.Education, q.Education,
		q.Experience, q.Experience,
		q.StartTime, q.StartTime,
		q.EndTime, q.EndTime,
	).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT id, name, IFNULL(phone_enc,''), IFNULL(id_number_enc,''), IFNULL(phone_idx,''), IFNULL(id_number_idx,''), IFNULL(skills,''), IFNULL(education,''), IFNULL(experience,''), institution_id, department_id, team_id, phone_verified_at, id_number_verified_at, created_at, updated_at
		FROM candidates
		WHERE deleted_at IS NULL AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		)
		AND (?='' OR name LIKE CONCAT('%', ?, '%') OR skills LIKE CONCAT('%', ?, '%') OR education LIKE CONCAT('%', ?, '%'))
		AND (?='' OR skills LIKE CONCAT('%', ?, '%'))
		AND (?='' OR education LIKE CONCAT('%', ?, '%'))
		AND (?='' OR experience LIKE CONCAT('%', ?, '%'))
		AND (?='' OR DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ') >= ?)
		AND (?='' OR DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ') <= ?)
		ORDER BY `+orderExpr+`
		LIMIT ? OFFSET ?`,
		q.Keyword, q.Keyword, q.Keyword, q.Keyword,
		q.Skills, q.Skills,
		q.Education, q.Education,
		q.Experience, q.Experience,
		q.StartTime, q.StartTime,
		q.EndTime, q.EndTime,
		q.PageSize, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []candidateRow
	for rows.Next() {
		var it candidateRow
		if err := rows.Scan(&it.ID, &it.Name, &it.PhoneEnc, &it.IDNumberEnc, &it.PhoneIdx, &it.IDNumberIdx, &it.Skills, &it.Education, &it.Experience, &it.InstitutionID, &it.DepartmentID, &it.TeamID, &it.PhoneVerifiedAt, &it.IDVerifiedAt, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, it)
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *Repository) GetByIDScoped(ctx context.Context, id int64, scope rbac.EffectiveScope) (*candidateRow, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DROP TEMPORARY TABLE IF EXISTS user_scope_filter"); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, "CREATE TEMPORARY TABLE user_scope_filter (scope_type VARCHAR(32), value_id BIGINT)"); err != nil {
		return nil, err
	}
	for it := range scope.Institutions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('institution', ?)", it); err != nil {
			return nil, err
		}
	}
	for it := range scope.Departments {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('department', ?)", it); err != nil {
			return nil, err
		}
	}
	for it := range scope.Teams {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('team', ?)", it); err != nil {
			return nil, err
		}
	}
	row := tx.QueryRowContext(ctx, `
		SELECT id, name, IFNULL(phone_enc,''), IFNULL(id_number_enc,''), IFNULL(phone_idx,''), IFNULL(id_number_idx,''), IFNULL(skills,''), IFNULL(education,''), IFNULL(experience,''), institution_id, department_id, team_id, phone_verified_at, id_number_verified_at, created_at, updated_at
		FROM candidates
		WHERE id=? AND deleted_at IS NULL
		  AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  )`, id)
	var out candidateRow
	if err := row.Scan(&out.ID, &out.Name, &out.PhoneEnc, &out.IDNumberEnc, &out.PhoneIdx, &out.IDNumberIdx, &out.Skills, &out.Education, &out.Experience, &out.InstitutionID, &out.DepartmentID, &out.TeamID, &out.PhoneVerifiedAt, &out.IDVerifiedAt, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *Repository) WriteAuditTx(ctx context.Context, tx *sql.Tx, entityID int64, action, source string, before, after interface{}, actor int64) error {
	beforeJSON, _ := json.Marshal(before)
	afterJSON, _ := json.Marshal(after)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('candidate', ?, ?, ?, ?, ?, ?, NOW())`,
		entityID, action, source, string(beforeJSON), string(afterJSON), actor,
	)
	return err
}

func (r *Repository) WriteImportBatchTx(ctx context.Context, tx *sql.Tx, filename string, result *ImportResult, actor int64) error {
	feedback, _ := json.Marshal(result)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO candidate_import_batches(filename, total_rows, success_rows, failed_rows, feedback, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW())`,
		filename, result.Total, result.Success, result.Failed, string(feedback), actor,
	)
	return err
}
