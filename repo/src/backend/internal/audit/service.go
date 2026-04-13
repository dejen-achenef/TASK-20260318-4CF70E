package audit

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Entry struct {
	EntityType string      `json:"entity_type"`
	EntityID   int64       `json:"entity_id"`
	Action     string      `json:"action"`
	Source     string      `json:"source"`
	Before     interface{} `json:"before"`
	After      interface{} `json:"after"`
	ActorUserID int64      `json:"actor_user_id"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func (s *Service) AppendTx(ctx context.Context, tx *sql.Tx, e Entry) error {
	beforeJSON, _ := json.Marshal(e.Before)
	afterJSON, _ := json.Marshal(e.After)
	_, err := tx.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, NOW())`,
		e.EntityType, e.EntityID, e.Action, e.Source, string(beforeJSON), string(afterJSON), e.ActorUserID,
	)
	return err
}

type Query struct {
	EntityType string
	Action     string
	Source     string
	ActorUserID int64
	Scope      rbac.EffectiveScope
}

type Row struct {
	ID          int64  `json:"id"`
	EntityType  string `json:"entity_type"`
	EntityID    int64  `json:"entity_id"`
	Action      string `json:"action"`
	Source      string `json:"source"`
	Before      string `json:"before"`
	After       string `json:"after"`
	ActorUserID int64  `json:"actor_user_id"`
	CreatedAt   string `json:"created_at"`
}

func (s *Service) Query(ctx context.Context, q Query) ([]Row, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := seedScopeFilter(ctx, tx, q.Scope); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT DISTINCT al.id, al.entity_type, al.entity_id, al.action, IFNULL(al.source,''), IFNULL(al.snapshot_before,''), IFNULL(al.snapshot_after,''), al.actor_user_id, DATE_FORMAT(al.created_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM audit_logs al
		LEFT JOIN candidates c ON al.entity_type='candidate' AND c.id=al.entity_id
		LEFT JOIN qualifications qf ON al.entity_type='qualification' AND qf.id=al.entity_id
		LEFT JOIN case_ledger cl ON al.entity_type='case' AND cl.id=al.entity_id
		LEFT JOIN fees fe ON al.entity_type='fee' AND fe.id=al.entity_id
		LEFT JOIN file_references fr ON al.entity_type='file' AND fr.file_id=al.entity_id
		LEFT JOIN candidates c2 ON fr.entity_type='candidate' AND c2.id=fr.entity_id
		LEFT JOIN qualifications q2 ON fr.entity_type='qualification' AND q2.id=fr.entity_id
		LEFT JOIN case_ledger cl2 ON fr.entity_type='case' AND cl2.id=fr.entity_id
		LEFT JOIN user_scopes us ON al.entity_type='permission_change' AND us.user_id=al.entity_id
		LEFT JOIN data_scopes ds ON us.scope_id=ds.id
		WHERE (?='' OR al.entity_type=?)
		  AND (?='' OR al.action=?)
		  AND (?='' OR al.source=?)
		  AND (?=0 OR al.actor_user_id=?)
		  AND (
		    (al.entity_type='candidate' AND (
		      c.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		      OR c.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		      OR c.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		    ))
		    OR (al.entity_type='qualification' AND (
		      qf.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		      OR qf.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		      OR qf.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		    ))
		    OR (al.entity_type='case' AND (
		      cl.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		      OR cl.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		      OR cl.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		    ))
		    OR (al.entity_type='fee' AND (
		      fe.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		      OR fe.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		      OR fe.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		    ))
		    OR (al.entity_type='file' AND (
		      (fr.entity_type='candidate' AND (
		        c2.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		        OR c2.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		        OR c2.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		      ))
		      OR (fr.entity_type='qualification' AND (
		        q2.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		        OR q2.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		        OR q2.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		      ))
		      OR (fr.entity_type='case' AND (
		        cl2.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
		        OR cl2.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
		        OR cl2.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		      ))
		    ))
		    OR (al.entity_type='permission_change' AND (
		      (ds.scope_type='institution' AND ds.scope_value IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution'))
		      OR (ds.scope_type='department' AND ds.scope_value IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department'))
		      OR (ds.scope_type='team' AND ds.scope_value IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team'))
		    ))
		  )
		ORDER BY al.id DESC`,
		q.EntityType, q.EntityType, q.Action, q.Action, q.Source, q.Source, q.ActorUserID, q.ActorUserID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.ID, &r.EntityType, &r.EntityID, &r.Action, &r.Source, &r.Before, &r.After, &r.ActorUserID, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) ExportCSV(ctx context.Context, q Query, outDir string) (string, error) {
	items, err := s.Query(ctx, q)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(outDir, "audit_logs_export_"+time.Now().Format("20060102150405")+".csv")
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	_ = w.Write([]string{"id", "entity_type", "entity_id", "action", "source", "before", "after", "actor_user_id", "created_at"})
	for _, it := range items {
		_ = w.Write([]string{
			strconv.FormatInt(it.ID, 10), it.EntityType, strconv.FormatInt(it.EntityID, 10), it.Action, it.Source, it.Before, it.After, strconv.FormatInt(it.ActorUserID, 10), it.CreatedAt,
		})
	}
	return path, nil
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
