package rbac

import (
	"context"
	"database/sql"
)

type Repository interface {
	LoadUserAuth(ctx context.Context, userID int64) (username string, roles []string, permissions []string, err error)
	LoadUserScopes(ctx context.Context, userID int64) (EffectiveScope, error)
	ListCasesByScope(ctx context.Context, scope EffectiveScope) ([]CaseRecord, error)
	GetUserRoleIDs(ctx context.Context, userID int64) ([]int64, error)
	SetUserRoleIDs(ctx context.Context, userID int64, roleIDs []int64) error
}

type CaseRecord struct {
	ID            int64  `json:"id"`
	CaseID        string `json:"case_id"`
	InstitutionID int64  `json:"institution_id"`
	DepartmentID  int64  `json:"department_id"`
	TeamID        int64  `json:"team_id"`
	Title         string `json:"title"`
}

type SQLRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) LoadUserAuth(ctx context.Context, userID int64) (string, []string, []string, error) {
	var username string
	if err := r.db.QueryRowContext(ctx, "SELECT username FROM users WHERE id = ?", userID).Scan(&username); err != nil {
		return "", nil, nil, err
	}

	roleRows, err := r.db.QueryContext(ctx, `
		SELECT r.name
		FROM roles r
		INNER JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = ?`, userID)
	if err != nil {
		return "", nil, nil, err
	}
	defer roleRows.Close()

	var roles []string
	for roleRows.Next() {
		var role string
		if err := roleRows.Scan(&role); err != nil {
			return "", nil, nil, err
		}
		roles = append(roles, role)
	}

	permissionRows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT p.code
		FROM permissions p
		INNER JOIN role_permissions rp ON rp.permission_id = p.id
		INNER JOIN user_roles ur ON ur.role_id = rp.role_id
		WHERE ur.user_id = ?`, userID)
	if err != nil {
		return "", nil, nil, err
	}
	defer permissionRows.Close()

	var permissions []string
	for permissionRows.Next() {
		var code string
		if err := permissionRows.Scan(&code); err != nil {
			return "", nil, nil, err
		}
		permissions = append(permissions, code)
	}

	return username, roles, permissions, nil
}

func (r *SQLRepository) LoadUserScopes(ctx context.Context, userID int64) (EffectiveScope, error) {
	scope := NewEffectiveScope()
	rows, err := r.db.QueryContext(ctx, `
		SELECT ds.scope_type, ds.scope_value
		FROM data_scopes ds
		INNER JOIN user_scopes us ON us.scope_id = ds.id
		WHERE us.user_id = ?`, userID)
	if err != nil {
		return scope, err
	}
	defer rows.Close()

	for rows.Next() {
		var scopeType string
		var scopeValue int64
		if err := rows.Scan(&scopeType, &scopeValue); err != nil {
			return scope, err
		}

		switch ScopeType(scopeType) {
		case ScopeInstitution:
			scope.Institutions[scopeValue] = struct{}{}
		case ScopeDepartment:
			scope.Departments[scopeValue] = struct{}{}
		case ScopeTeam:
			scope.Teams[scopeValue] = struct{}{}
		}
	}
	return scope, nil
}

func (r *SQLRepository) ListCasesByScope(ctx context.Context, scope EffectiveScope) ([]CaseRecord, error) {
	query := `
		SELECT id, case_id, institution_id, department_id, team_id, title
		FROM compliance_cases
		WHERE
			(institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution'))
			OR (department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department'))
			OR (team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team'))`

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

	for id := range scope.Institutions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('institution', ?)", id); err != nil {
			return nil, err
		}
	}
	for id := range scope.Departments {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('department', ?)", id); err != nil {
			return nil, err
		}
	}
	for id := range scope.Teams {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('team', ?)", id); err != nil {
			return nil, err
		}
	}

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []CaseRecord
	for rows.Next() {
		var c CaseRecord
		if err := rows.Scan(&c.ID, &c.CaseID, &c.InstitutionID, &c.DepartmentID, &c.TeamID, &c.Title); err != nil {
			return nil, err
		}
		records = append(records, c)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return records, nil
}

func (r *SQLRepository) GetUserRoleIDs(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT role_id FROM user_roles WHERE user_id=? ORDER BY role_id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func (r *SQLRepository) SetUserRoleIDs(ctx context.Context, userID int64, roleIDs []int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM user_roles WHERE user_id=?", userID); err != nil {
		return err
	}
	for _, roleID := range roleIDs {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_roles(user_id, role_id) VALUES (?, ?)", userID, roleID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
