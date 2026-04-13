package match

import (
	"context"
	"database/sql"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListCandidatesByScope(ctx context.Context, scope rbac.EffectiveScope, req CandidateMatchRequest) ([]CandidateLite, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return nil, err
	}

	start, end := parseWindow(req.StartTime, req.EndTime)
	rows, err := tx.QueryContext(ctx, `
		SELECT id, name, IFNULL(skills,''), IFNULL(education,''), IFNULL(experience,''), institution_id, department_id, team_id, DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM candidates
		WHERE deleted_at IS NULL
		  AND (? = '' OR name LIKE CONCAT('%', ?, '%') OR skills LIKE CONCAT('%', ?, '%') OR education LIKE CONCAT('%', ?, '%'))
		  AND (? = '0001-01-01T00:00:00Z' OR updated_at >= ?)
		  AND (? = '9999-12-31T23:59:59Z' OR updated_at <= ?)
		  AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  )`,
		req.Keyword, req.Keyword, req.Keyword, req.Keyword, start.Format(time.RFC3339), start, end.Format(time.RFC3339), end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CandidateLite
	for rows.Next() {
		var it CandidateLite
		if err := rows.Scan(&it.ID, &it.Name, &it.Skills, &it.Education, &it.Experience, &it.Institution, &it.Department, &it.Team, &it.UpdatedAtRaw); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repository) ListPositionsByScope(ctx context.Context, scope rbac.EffectiveScope, req PositionMatchRequest) ([]PositionLite, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, scope); err != nil {
		return nil, err
	}

	start, end := parseWindow(req.StartTime, req.EndTime)
	rows, err := tx.QueryContext(ctx, `
		SELECT id, title, IFNULL(skills_required,''), IFNULL(education_required,''), min_experience_years, institution_id, department_id, team_id, DATE_FORMAT(updated_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM positions
		WHERE deleted_at IS NULL
		  AND (? = '' OR title LIKE CONCAT('%', ?, '%') OR skills_required LIKE CONCAT('%', ?, '%') OR education_required LIKE CONCAT('%', ?, '%'))
		  AND (? = '0001-01-01T00:00:00Z' OR updated_at >= ?)
		  AND (? = '9999-12-31T23:59:59Z' OR updated_at <= ?)
		  AND (
			institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  )`,
		req.Keyword, req.Keyword, req.Keyword, req.Keyword, start.Format(time.RFC3339), start, end.Format(time.RFC3339), end,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PositionLite
	for rows.Next() {
		var it PositionLite
		if err := rows.Scan(&it.ID, &it.Title, &it.SkillsRequired, &it.EducationRequired, &it.MinExperienceYears, &it.Institution, &it.Department, &it.Team, &it.UpdatedAtRaw); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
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

func parseWindow(startText, endText string) (time.Time, time.Time) {
	start := time.Time{}
	end := time.Date(9999, 12, 31, 23, 59, 59, 0, time.UTC)
	if startText != "" {
		if t, err := time.Parse(time.RFC3339, startText); err == nil {
			start = t
		}
	}
	if endText != "" {
		if t, err := time.Parse(time.RFC3339, endText); err == nil {
			end = t
		}
	}
	return start, end
}
