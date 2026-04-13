package fileplatform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"pharma-compliance-platform/src/backend/internal/audit"
	"pharma-compliance-platform/src/backend/internal/rbac"
)

var (
	ErrAuthScopeDenied = errors.New("AUTH_SCOPE_DENIED")
)

var allowedExt = map[string]struct{}{
	".json": {}, ".pdf": {}, ".png": {}, ".jpg": {}, ".jpeg": {}, ".txt": {}, ".csv": {}, ".doc": {}, ".docx": {},
}

var allowedMimeByExt = map[string][]string{
	".pdf":  {"application/pdf"},
	".png":  {"image/png"},
	".jpg":  {"image/jpeg"},
	".jpeg": {"image/jpeg"},
	".txt":  {"text/plain", "application/octet-stream"},
	".csv":  {"text/plain", "text/csv", "application/octet-stream"},
	".json": {"application/json", "text/plain"},
	".doc":  {"application/octet-stream"},
	".docx": {"application/zip"},
}

type Service struct {
	db           *sql.DB
	permDir      string
	tempDir      string
	exportDir    string
	auditService *audit.Service
}

func NewService(db *sql.DB, auditService *audit.Service, root string) *Service {
	return &Service{
		db:           db,
		permDir:      filepath.Join(root, "storage", "files"),
		tempDir:      filepath.Join(root, "storage", "tmp"),
		exportDir:    filepath.Join(root, "storage", "exports"),
		auditService: auditService,
	}
}

type UploadInitRequest struct {
	FileName   string `json:"file_name"`
	FileSize   int64  `json:"file_size"`
	ChunkSize  int64  `json:"chunk_size"`
	ModuleName string `json:"module_name"`
	EntityType string `json:"entity_type"`
	EntityID   int64  `json:"entity_id"`
	FieldName  string `json:"field_name"`
}

type UploadInitResponse struct {
	UploadID  string `json:"upload_id"`
	ChunkSize int64  `json:"chunk_size"`
	TempPath  string `json:"temp_path"`
}

func (s *Service) UploadInit(ctx context.Context, req UploadInitRequest, actorID int64, scope rbac.EffectiveScope) (*UploadInitResponse, error) {
	if req.FileName == "" || req.FileSize <= 0 {
		return nil, errors.New("invalid file metadata")
	}
	ext := strings.ToLower(filepath.Ext(req.FileName))
	if _, ok := allowedExt[ext]; !ok {
		return nil, errors.New("file extension not allowed")
	}
	if req.ChunkSize <= 0 {
		req.ChunkSize = 1024 * 1024
	}
	if err := validateUploadReferenceShape(req.ModuleName, req.EntityType, req.EntityID); err != nil {
		return nil, err
	}
	if req.EntityType != "" {
		ok, err := s.entityInScope(ctx, s.db, req.EntityType, req.EntityID, scope)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrAuthScopeDenied
		}
	}
	uploadID := uuid.NewString()
	tempPath := filepath.Join(s.tempDir, uploadID)
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		return nil, err
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO file_upload_sessions(upload_id, file_name, file_size, chunk_size, status, module_name, entity_type, entity_id, field_name, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'initiated', ?, ?, ?, ?, ?, NOW(), NOW())`,
		uploadID, req.FileName, req.FileSize, req.ChunkSize, req.ModuleName, req.EntityType, req.EntityID, req.FieldName, actorID)
	if err != nil {
		return nil, err
	}
	return &UploadInitResponse{UploadID: uploadID, ChunkSize: req.ChunkSize, TempPath: tempPath}, nil
}

func (s *Service) UploadChunk(ctx context.Context, uploadID string, chunkIndex int, chunk multipart.File, actorID int64) error {
	if uploadID == "" || chunkIndex < 0 {
		return errors.New("invalid chunk request")
	}
	if !s.uploadOwnedByActor(ctx, uploadID, actorID) {
		return ErrAuthScopeDenied
	}
	tempPath := filepath.Join(s.tempDir, uploadID)
	if err := os.MkdirAll(tempPath, 0o755); err != nil {
		return err
	}
	chunkPath := filepath.Join(tempPath, strconv.Itoa(chunkIndex)+".part")
	dst, err := os.Create(chunkPath)
	if err != nil {
		return err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, chunk); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO file_upload_chunks(upload_id, chunk_index, size_bytes, created_at)
		VALUES (?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE size_bytes=VALUES(size_bytes), created_at=NOW()`, uploadID, chunkIndex, fileSize(chunkPath)); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE file_upload_sessions SET status='uploading', updated_at=NOW() WHERE upload_id=?", uploadID)
	return err
}

type CompleteResult struct {
	FileID   int64  `json:"file_id"`
	SHA256   string `json:"sha256"`
	Reused   bool   `json:"reused_existing"`
	FileName string `json:"file_name"`
}

func (s *Service) Complete(ctx context.Context, uploadID string, actorID int64, scope rbac.EffectiveScope) (*CompleteResult, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var fileName string
	var moduleName, entityType, fieldName string
	var entityID int64
	var createdBy int64
	err = tx.QueryRowContext(ctx, `
		SELECT file_name, IFNULL(module_name,''), IFNULL(entity_type,''), IFNULL(field_name,''), IFNULL(entity_id,0), created_by
		FROM file_upload_sessions WHERE upload_id=?`, uploadID).Scan(&fileName, &moduleName, &entityType, &fieldName, &entityID, &createdBy)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrAuthScopeDenied
		}
		return nil, err
	}
	if createdBy != actorID {
		return nil, ErrAuthScopeDenied
	}
	if err := validateUploadReferenceShape(moduleName, entityType, entityID); err != nil {
		return nil, err
	}
	if entityType != "" {
		ok, err := s.entityInScope(ctx, tx, entityType, entityID, scope)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrAuthScopeDenied
		}
	}

	tempPath := filepath.Join(s.tempDir, uploadID)
	finalTemp := filepath.Join(tempPath, "assembled.bin")
	if err := assembleChunks(tx, uploadID, tempPath, finalTemp); err != nil {
		return nil, err
	}
	if err := validateFileContent(finalTemp, fileName); err != nil {
		_, _ = tx.ExecContext(ctx, "UPDATE file_upload_sessions SET status='failed', updated_at=NOW() WHERE upload_id=?", uploadID)
		return nil, err
	}

	sum, size, err := sha256OfFile(finalTemp)
	if err != nil {
		return nil, err
	}
	var existingID int64
	err = tx.QueryRowContext(ctx, "SELECT id FROM file_objects WHERE sha256 = ?", sum).Scan(&existingID)
	reused := false
	var fileID int64
	if err == nil {
		reused = true
		fileID = existingID
	} else if err == sql.ErrNoRows {
		if err := os.MkdirAll(s.permDir, 0o755); err != nil {
			return nil, err
		}
		storedName := sum + strings.ToLower(filepath.Ext(fileName))
		permanentPath := filepath.Join(s.permDir, storedName)
		if err := os.Rename(finalTemp, permanentPath); err != nil {
			return nil, err
		}
		res, err := tx.ExecContext(ctx, `
			INSERT INTO file_objects(file_name, ext, size_bytes, sha256, storage_path, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, NOW())`,
			fileName, strings.ToLower(filepath.Ext(fileName)), size, sum, permanentPath, actorID)
		if err != nil {
			return nil, err
		}
		fileID, err = res.LastInsertId()
		if err != nil {
			return nil, err
		}
	} else {
		return nil, err
	}

	if moduleName != "" || entityType != "" || entityID != 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO file_references(file_id, module_name, entity_type, entity_id, field_name, created_at)
			VALUES (?, ?, ?, ?, ?, NOW())`, fileID, moduleName, entityType, entityID, fieldName); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE file_upload_sessions SET status='completed', file_id=?, updated_at=NOW() WHERE upload_id=?", fileID, uploadID); err != nil {
		return nil, err
	}
	_ = s.auditService.AppendTx(ctx, tx, audit.Entry{
		EntityType: "file", EntityID: fileID, Action: "upload_complete", Source: "fileplatform",
		Before: nil, After: map[string]interface{}{"sha256": sum, "reused": reused, "upload_id": uploadID}, ActorUserID: actorID,
	})
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	_ = os.RemoveAll(tempPath)
	return &CompleteResult{FileID: fileID, SHA256: sum, Reused: reused, FileName: fileName}, nil
}

func (s *Service) GetFile(ctx context.Context, fileID int64, scope rbac.EffectiveScope) (map[string]interface{}, error) {
	if err := ensureFileInScope(ctx, s.db, fileID, scope); err != nil {
		return nil, err
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT id, file_name, ext, size_bytes, sha256, storage_path, created_by, DATE_FORMAT(created_at, '%Y-%m-%dT%H:%i:%sZ')
		FROM file_objects WHERE id=?`, fileID)
	var id, size, createdBy int64
	var name, ext, sha, path, createdAt string
	if err := row.Scan(&id, &name, &ext, &size, &sha, &path, &createdBy, &createdAt); err != nil {
		return nil, err
	}
	_ = path
	return map[string]interface{}{
		"id": id, "file_name": name, "ext": ext, "size_bytes": size, "sha256": sha,
		"created_by": createdBy, "created_at": createdAt,
	}, nil
}

func ensureFileInScope(ctx context.Context, db *sql.DB, fileID int64, scope rbac.EffectiveScope) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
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
	var count int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(1)
		FROM file_references fr
		LEFT JOIN candidates c ON fr.entity_type='candidate' AND c.id=fr.entity_id
		LEFT JOIN qualifications q ON fr.entity_type='qualification' AND q.id=fr.entity_id
		LEFT JOIN case_ledger cl ON fr.entity_type='case' AND cl.id=fr.entity_id
		WHERE fr.file_id=?
		  AND (
			(fr.entity_type='candidate' AND (
				c.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
				OR c.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
				OR c.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
			))
			OR (fr.entity_type='qualification' AND (
				q.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
				OR q.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
				OR q.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
			))
			OR (fr.entity_type='case' AND (
				cl.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
				OR cl.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
				OR cl.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
			))
		  )`, fileID).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

func (s *Service) ExportBackup(ctx context.Context, actorID int64, scope rbac.EffectiveScope) (string, error) {
	if err := os.MkdirAll(s.exportDir, 0o755); err != nil {
		return "", err
	}
	payload := map[string]interface{}{}
	refs, objs, err := s.queryScopedBackupRows(ctx, scope)
	if err != nil {
		return "", err
	}
	payload["file_references"] = refs
	payload["file_objects"] = objs
	filePath := filepath.Join(s.exportDir, "backup_"+time.Now().Format("20060102150405")+".json")
	raw, _ := json.MarshalIndent(payload, "", "  ")
	if err := os.WriteFile(filePath, raw, 0o644); err != nil {
		return "", err
	}
	_, _ = s.db.ExecContext(ctx, `
		INSERT INTO audit_logs(entity_type, entity_id, action, source, snapshot_before, snapshot_after, actor_user_id, created_at)
		VALUES ('backup', 0, 'export', 'fileplatform', NULL, ?, ?, NOW())`, string(raw), actorID)
	return filePath, nil
}

func (s *Service) ImportBackup(ctx context.Context, backup multipart.File, actorID int64, scope rbac.EffectiveScope) (map[string]int, error) {
	var payload map[string][]map[string]interface{}
	if err := json.NewDecoder(backup).Decode(&payload); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	stats := map[string]int{}
	allowedObjectIDs := map[int64]struct{}{}
	if rows, ok := payload["file_references"]; ok {
		for _, row := range rows {
			ref := fileReferenceRow{
				ID:         toInt64(row["id"]),
				FileID:     toInt64(row["file_id"]),
				ModuleName: toString(row["module_name"]),
				EntityType: toString(row["entity_type"]),
				EntityID:   toInt64(row["entity_id"]),
				FieldName:  toString(row["field_name"]),
				CreatedAt:  toString(row["created_at"]),
			}
			okRef, err := s.referenceInScopeTx(ctx, tx, ref, scope)
			if err != nil {
				return nil, err
			}
			if !okRef {
				return nil, errors.New("file reference out of allowed data scope")
			}
			allowedObjectIDs[ref.FileID] = struct{}{}
			_, _ = tx.ExecContext(ctx, `
				INSERT IGNORE INTO file_references(id, file_id, module_name, entity_type, entity_id, field_name, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)`,
				ref.ID, ref.FileID, ref.ModuleName, ref.EntityType, ref.EntityID, ref.FieldName, ref.CreatedAt)
			stats["file_references"]++
		}
	}
	if rows, ok := payload["file_objects"]; ok {
		for _, row := range rows {
			fileID := toInt64(row["id"])
			if _, ok := allowedObjectIDs[fileID]; !ok {
				continue
			}
			_, _ = tx.ExecContext(ctx, `
				INSERT IGNORE INTO file_objects(id, file_name, ext, size_bytes, sha256, storage_path, created_by, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				fileID, toString(row["file_name"]), toString(row["ext"]), toInt64(row["size_bytes"]), toString(row["sha256"]), toString(row["storage_path"]), toInt64(row["created_by"]), toString(row["created_at"]))
			stats["file_objects"]++
		}
	}
	// Intentionally refuse historical audit log import to preserve append-only authority.
	_ = s.auditService.AppendTx(ctx, tx, audit.Entry{
		EntityType: "backup", EntityID: 0, Action: "import", Source: "fileplatform",
		Before: nil, After: stats, ActorUserID: actorID,
	})
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return stats, nil
}

type fileReferenceRow struct {
	ID         int64
	FileID     int64
	ModuleName string
	EntityType string
	EntityID   int64
	FieldName  string
	CreatedAt  string
}

func (s *Service) referenceInScopeTx(ctx context.Context, tx *sql.Tx, row fileReferenceRow, scope rbac.EffectiveScope) (bool, error) {
	if _, err := tx.ExecContext(ctx, "DROP TEMPORARY TABLE IF EXISTS user_scope_filter"); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, "CREATE TEMPORARY TABLE user_scope_filter (scope_type VARCHAR(32), value_id BIGINT)"); err != nil {
		return false, err
	}
	for id := range scope.Institutions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('institution', ?)", id); err != nil {
			return false, err
		}
	}
	for id := range scope.Departments {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('department', ?)", id); err != nil {
			return false, err
		}
	}
	for id := range scope.Teams {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('team', ?)", id); err != nil {
			return false, err
		}
	}
	var count int
	switch row.EntityType {
	case "candidate":
		err := tx.QueryRowContext(ctx, `
			SELECT COUNT(1) FROM candidates
			WHERE id=? AND (
				institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
				OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
				OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
			)`, row.EntityID).Scan(&count)
		return count > 0, err
	case "qualification":
		err := tx.QueryRowContext(ctx, `
			SELECT COUNT(1) FROM qualifications
			WHERE id=? AND (
				institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
				OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
				OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
			)`, row.EntityID).Scan(&count)
		return count > 0, err
	case "case":
		err := tx.QueryRowContext(ctx, `
			SELECT COUNT(1) FROM case_ledger
			WHERE id=? AND (
				institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
				OR department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
				OR team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
			)`, row.EntityID).Scan(&count)
		return count > 0, err
	default:
		return false, nil
	}
}

func (s *Service) queryScopedBackupRows(ctx context.Context, scope rbac.EffectiveScope) ([]map[string]interface{}, []map[string]interface{}, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DROP TEMPORARY TABLE IF EXISTS user_scope_filter"); err != nil {
		return nil, nil, err
	}
	if _, err := tx.ExecContext(ctx, "CREATE TEMPORARY TABLE user_scope_filter (scope_type VARCHAR(32), value_id BIGINT)"); err != nil {
		return nil, nil, err
	}
	for id := range scope.Institutions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('institution', ?)", id); err != nil {
			return nil, nil, err
		}
	}
	for id := range scope.Departments {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('department', ?)", id); err != nil {
			return nil, nil, err
		}
	}
	for id := range scope.Teams {
		if _, err := tx.ExecContext(ctx, "INSERT INTO user_scope_filter(scope_type, value_id) VALUES ('team', ?)", id); err != nil {
			return nil, nil, err
		}
	}
	refRows, err := tx.QueryContext(ctx, `
		SELECT fr.id, fr.file_id, fr.module_name, fr.entity_type, fr.entity_id, fr.field_name, fr.created_at
		FROM file_references fr
		LEFT JOIN candidates c ON fr.entity_type='candidate' AND c.id=fr.entity_id
		LEFT JOIN qualifications q ON fr.entity_type='qualification' AND q.id=fr.entity_id
		LEFT JOIN case_ledger cl ON fr.entity_type='case' AND cl.id=fr.entity_id
		WHERE
		  (fr.entity_type='candidate' AND (
			c.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR c.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR c.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  ))
		  OR (fr.entity_type='qualification' AND (
			q.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR q.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR q.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  ))
		  OR (fr.entity_type='case' AND (
			cl.institution_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='institution')
			OR cl.department_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='department')
			OR cl.team_id IN (SELECT value_id FROM user_scope_filter WHERE scope_type='team')
		  ))`)
	if err != nil {
		return nil, nil, err
	}
	defer refRows.Close()
	refs := []map[string]interface{}{}
	fileIDs := map[int64]struct{}{}
	for refRows.Next() {
		var id, fileID, entityID int64
		var moduleName, entityType, fieldName string
		var createdAt time.Time
		if err := refRows.Scan(&id, &fileID, &moduleName, &entityType, &entityID, &fieldName, &createdAt); err != nil {
			return nil, nil, err
		}
		fileIDs[fileID] = struct{}{}
		refs = append(refs, map[string]interface{}{
			"id": id, "file_id": fileID, "module_name": moduleName, "entity_type": entityType, "entity_id": entityID, "field_name": fieldName, "created_at": createdAt.Format(time.RFC3339),
		})
	}
	objs := []map[string]interface{}{}
	for fileID := range fileIDs {
		row := tx.QueryRowContext(ctx, `SELECT id, file_name, ext, size_bytes, sha256, storage_path, created_by, created_at FROM file_objects WHERE id=?`, fileID)
		var id, size, createdBy int64
		var name, ext, sha, storagePath string
		var createdAt time.Time
		if err := row.Scan(&id, &name, &ext, &size, &sha, &storagePath, &createdBy, &createdAt); err != nil {
			return nil, nil, err
		}
		objs = append(objs, map[string]interface{}{
			"id": id, "file_name": name, "ext": ext, "size_bytes": size, "sha256": sha, "storage_path": storagePath, "created_by": createdBy, "created_at": createdAt.Format(time.RFC3339),
		})
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return refs, objs, nil
}

func assembleChunks(tx *sql.Tx, uploadID, chunkDir, outPath string) error {
	rows, err := tx.Query("SELECT chunk_index FROM file_upload_chunks WHERE upload_id=? ORDER BY chunk_index ASC", uploadID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()
	for rows.Next() {
		var idx int
		if err := rows.Scan(&idx); err != nil {
			return err
		}
		part := filepath.Join(chunkDir, strconv.Itoa(idx)+".part")
		in, err := os.Open(part)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			in.Close()
			return err
		}
		in.Close()
	}
	return nil
}

func sha256OfFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	hasher := sha256.New()
	size, err := io.Copy(hasher, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(hasher.Sum(nil)), size, nil
}

func fileSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.Size()
}

func validateFileContent(path, fileName string) error {
	ext := strings.ToLower(filepath.Ext(fileName))
	if _, ok := allowedExt[ext]; !ok {
		return errors.New("file extension not allowed")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	header := make([]byte, 512)
	n, err := f.Read(header)
	if err != nil && err != io.EOF {
		return err
	}
	header = header[:n]
	detected := http.DetectContentType(header)
	if !mimeAllowedForExt(ext, detected) {
		return errors.New("file content does not match extension")
	}
	if ext == ".pdf" && !bytes.HasPrefix(header, []byte("%PDF-")) {
		return errors.New("file content does not match extension")
	}
	if ext == ".png" && (len(header) < 8 || !bytes.Equal(header[:8], []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a})) {
		return errors.New("file content does not match extension")
	}
	if (ext == ".jpg" || ext == ".jpeg") && (len(header) < 3 || header[0] != 0xff || header[1] != 0xd8 || header[2] != 0xff) {
		return errors.New("file content does not match extension")
	}
	if ext == ".docx" {
		if len(header) < 4 || !bytes.Equal(header[:4], []byte{'P', 'K', 0x03, 0x04}) {
			return errors.New("file content does not match extension")
		}
	}
	if ext == ".json" || ext == ".txt" || ext == ".csv" {
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if !utf8.Valid(body) {
			return errors.New("file content does not match extension")
		}
		if ext == ".json" {
			var dst interface{}
			if err := json.Unmarshal(body, &dst); err != nil {
				return errors.New("file content does not match extension")
			}
		}
	}
	return nil
}

func mimeAllowedForExt(ext, mime string) bool {
	allowed, ok := allowedMimeByExt[ext]
	if !ok {
		return false
	}
	for _, m := range allowed {
		if m == mime {
			return true
		}
	}
	return false
}

func queryAllRows(ctx context.Context, db *sql.DB, table string) ([]map[string]interface{}, error) {
	rows, err := db.QueryContext(ctx, "SELECT * FROM "+table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var result []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range cols {
			valuePtrs[i] = &values[i]
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}
		row := map[string]interface{}{}
		for i, col := range cols {
			v := values[i]
			if b, ok := v.([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = v
			}
		}
		result = append(result, row)
	}
	return result, nil
}

type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}

func validateUploadReferenceShape(moduleName, entityType string, entityID int64) error {
	hasAny := moduleName != "" || entityType != "" || entityID != 0
	hasAll := moduleName != "" && entityType != "" && entityID != 0
	if hasAny && !hasAll {
		return errors.New("invalid entity reference")
	}
	return nil
}

func (s *Service) uploadOwnedByActor(ctx context.Context, uploadID string, actorID int64) bool {
	var createdBy int64
	err := s.db.QueryRowContext(ctx, "SELECT created_by FROM file_upload_sessions WHERE upload_id=?", uploadID).Scan(&createdBy)
	if err != nil {
		return false
	}
	return createdBy == actorID
}

func (s *Service) entityInScope(ctx context.Context, q queryRower, entityType string, entityID int64, scope rbac.EffectiveScope) (bool, error) {
	if entityID == 0 {
		return false, nil
	}
	var institutionID, departmentID, teamID int64
	switch entityType {
	case "candidate":
		if err := q.QueryRowContext(ctx, "SELECT institution_id, department_id, team_id FROM candidates WHERE id=? AND deleted_at IS NULL", entityID).Scan(&institutionID, &departmentID, &teamID); err != nil {
			if err == sql.ErrNoRows {
				return false, nil
			}
			return false, err
		}
	case "qualification":
		if err := q.QueryRowContext(ctx, "SELECT institution_id, department_id, team_id FROM qualifications WHERE id=?", entityID).Scan(&institutionID, &departmentID, &teamID); err != nil {
			if err == sql.ErrNoRows {
				return false, nil
			}
			return false, err
		}
	case "case":
		if err := q.QueryRowContext(ctx, "SELECT institution_id, department_id, team_id FROM case_ledger WHERE id=?", entityID).Scan(&institutionID, &departmentID, &teamID); err != nil {
			if err == sql.ErrNoRows {
				return false, nil
			}
			return false, err
		}
	default:
		return false, nil
	}
	return scope.AllowsAny(institutionID, departmentID, teamID), nil
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func toInt64(v interface{}) int64 {
	switch x := v.(type) {
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(x, 10, 64)
		return n
	default:
		return 0
	}
}
