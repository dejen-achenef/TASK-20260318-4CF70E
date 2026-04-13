package candidate

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"mime/multipart"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
	"pharma-compliance-platform/src/backend/internal/security"
)

type Service struct {
	repo      candidateRepository
	encryptor *security.Encryptor
	indexPep  string
}

var ErrAuthScopeDenied = errors.New("AUTH_SCOPE_DENIED")

type candidateRepository interface {
	BeginTx(ctx context.Context) (*sql.Tx, error)
	ListByScope(ctx context.Context, scope rbac.EffectiveScope, q CandidateListQuery) ([]candidateRow, int, error)
	GetByIDScoped(ctx context.Context, id int64, scope rbac.EffectiveScope) (*candidateRow, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, id int64) (*candidateRow, error)
	UpdateTx(ctx context.Context, tx *sql.Tx, id int64, row candidateRow) error
	UpsertCustomFieldsTx(ctx context.Context, tx *sql.Tx, candidateID int64, fields map[string]string) error
	UpsertTagsTx(ctx context.Context, tx *sql.Tx, candidateID int64, tags []string) error
	WriteAuditTx(ctx context.Context, tx *sql.Tx, entityID int64, action, source string, before, after interface{}, actor int64) error
	GetCustomFields(ctx context.Context, candidateID int64) (map[string]string, error)
	GetTags(ctx context.Context, candidateID int64) ([]string, error)
	FindDuplicateTx(ctx context.Context, tx *sql.Tx, phoneIdx, idIdx string) (*candidateRow, error)
	CreateTx(ctx context.Context, tx *sql.Tx, row candidateRow) (int64, error)
	SoftDeleteTx(ctx context.Context, tx *sql.Tx, id int64) error
	WriteImportBatchTx(ctx context.Context, tx *sql.Tx, filename string, result *ImportResult, actor int64) error
}

func NewService(repo *Repository, encryptor *security.Encryptor, indexPepper string) *Service {
	return &Service{repo: repo, encryptor: encryptor, indexPep: indexPepper}
}

func (s *Service) List(ctx context.Context, scope rbac.EffectiveScope) ([]Candidate, error) {
	result, err := s.ListWithQuery(ctx, scope, CandidateListQuery{})
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

func (s *Service) ListWithQuery(ctx context.Context, scope rbac.EffectiveScope, q CandidateListQuery) (*CandidateListResult, error) {
	rows, total, err := s.repo.ListByScope(ctx, scope, q)
	if err != nil {
		return nil, err
	}
	items, err := s.hydrateCandidates(ctx, rows)
	if err != nil {
		return nil, err
	}
	page, pageSize, totalPages := normalizePagination(q.Page, q.PageSize, total)
	return &CandidateListResult{
		Items: items,
		Pagination: Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func normalizePagination(page, pageSize, total int) (int, int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return page, pageSize, totalPages
}

func (s *Service) Get(ctx context.Context, id int64, scope rbac.EffectiveScope) (*Candidate, error) {
	row, err := s.repo.GetByIDScoped(ctx, id, scope)
	if err != nil {
		return nil, err
	}
	list, err := s.hydrateCandidates(ctx, []candidateRow{*row})
	if err != nil {
		return nil, err
	}
	return &list[0], nil
}

func (s *Service) Create(ctx context.Context, scope rbac.EffectiveScope, input CandidateInput, actorID int64, requestSource string) (int64, error) {
	if !scope.AllowsAny(input.InstitutionID, input.DepartmentID, input.TeamID) {
		return 0, ErrAuthScopeDenied
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	duplicateOutOfScope, err := s.duplicateTargetOutOfScope(ctx, tx, scope, input)
	if err != nil {
		return 0, err
	}
	if duplicateOutOfScope {
		return 0, ErrAuthScopeDenied
	}
	id, err := s.upsertByDeterministicRules(ctx, tx, input)
	if err != nil {
		return 0, err
	}
	created, _ := s.repo.GetByIDTx(ctx, tx, id)
	_ = s.repo.WriteAuditTx(ctx, tx, id, "candidate_create_or_merge", requestSource, nil, created, actorID)
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Service) Update(ctx context.Context, id int64, scope rbac.EffectiveScope, input CandidateInput, actorID int64, requestSource string) error {
	if !scope.AllowsAny(input.InstitutionID, input.DepartmentID, input.TeamID) {
		return ErrAuthScopeDenied
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := s.repo.GetByIDScoped(ctx, id, scope); err != nil {
		return ErrAuthScopeDenied
	}
	before, err := s.repo.GetByIDTx(ctx, tx, id)
	if err != nil {
		return err
	}
	row, err := s.inputToRow(input)
	if err != nil {
		return err
	}
	if err := s.repo.UpdateTx(ctx, tx, id, row); err != nil {
		return err
	}
	if err := s.repo.UpsertCustomFieldsTx(ctx, tx, id, input.CustomFields); err != nil {
		return err
	}
	if err := s.repo.UpsertTagsTx(ctx, tx, id, input.Tags); err != nil {
		return err
	}
	after, _ := s.repo.GetByIDTx(ctx, tx, id)
	_ = s.repo.WriteAuditTx(ctx, tx, id, "candidate_update", requestSource, before, after, actorID)
	return tx.Commit()
}

func (s *Service) Merge(ctx context.Context, scope rbac.EffectiveScope, req MergeRequest, actorID int64, requestSource string) error {
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := s.repo.GetByIDScoped(ctx, req.PrimaryCandidateID, scope); err != nil {
		return ErrAuthScopeDenied
	}
	if _, err := s.repo.GetByIDScoped(ctx, req.MergeCandidateID, scope); err != nil {
		return ErrAuthScopeDenied
	}
	primary, err := s.repo.GetByIDTx(ctx, tx, req.PrimaryCandidateID)
	if err != nil {
		return err
	}
	secondary, err := s.repo.GetByIDTx(ctx, tx, req.MergeCandidateID)
	if err != nil {
		return err
	}

	before := map[string]interface{}{"primary": primary, "secondary": secondary}
	merged := mergeRows(*primary, *secondary)
	if err := s.repo.UpdateTx(ctx, tx, req.PrimaryCandidateID, merged); err != nil {
		return err
	}
	secFields, _ := s.repo.GetCustomFields(ctx, req.MergeCandidateID)
	priFields, _ := s.repo.GetCustomFields(ctx, req.PrimaryCandidateID)
	for k, v := range secFields {
		if priFields[k] == "" {
			priFields[k] = v
		}
	}
	if err := s.repo.UpsertCustomFieldsTx(ctx, tx, req.PrimaryCandidateID, priFields); err != nil {
		return err
	}
	secTags, _ := s.repo.GetTags(ctx, req.MergeCandidateID)
	priTags, _ := s.repo.GetTags(ctx, req.PrimaryCandidateID)
	tagSet := map[string]struct{}{}
	var union []string
	for _, t := range append(priTags, secTags...) {
		if _, ok := tagSet[t]; ok || t == "" {
			continue
		}
		tagSet[t] = struct{}{}
		union = append(union, t)
	}
	if err := s.repo.UpsertTagsTx(ctx, tx, req.PrimaryCandidateID, union); err != nil {
		return err
	}
	if err := s.repo.SoftDeleteTx(ctx, tx, req.MergeCandidateID); err != nil {
		return err
	}

	after, _ := s.repo.GetByIDTx(ctx, tx, req.PrimaryCandidateID)
	if err := s.repo.WriteAuditTx(ctx, tx, req.PrimaryCandidateID, "candidate_merge", requestSource, before, after, actorID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) Import(ctx context.Context, scope rbac.EffectiveScope, file *multipart.FileHeader, actorID int64, requestSource string) (*ImportResult, error) {
	result := &ImportResult{}
	f, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rows []CandidateInput
	if err := json.NewDecoder(f).Decode(&rows); err != nil {
		return nil, err
	}
	result.Total = len(rows)
	prevalidateImportRows(rows, scope, result)
	if result.Failed > 0 {
		for _, issue := range result.Errors {
			if issue.Reason == "AUTH_SCOPE_DENIED: row out of allowed data scope" {
				return result, errors.New("AUTH_SCOPE_DENIED")
			}
		}
		return result, errors.New("import failed validation; no records committed")
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if dupRow, denied, err := s.firstOutOfScopeDuplicateRow(ctx, tx, scope, rows); err != nil {
		result.Failed++
		result.Errors = append(result.Errors, ImportError{Row: dupRow, Reason: err.Error()})
		return result, err
	} else if denied {
		result.Failed++
		result.Errors = append(result.Errors, ImportError{Row: dupRow, Reason: "AUTH_SCOPE_DENIED: duplicate target out of allowed data scope"})
		return result, ErrAuthScopeDenied
	}
	for i, row := range rows {
		if _, err := s.upsertByDeterministicRules(ctx, tx, row); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: i + 1, Reason: err.Error()})
			return result, errors.New("import failed validation; no records committed")
		}
		result.Success++
	}
	if err := s.repo.WriteImportBatchTx(ctx, tx, file.Filename, result, actorID); err != nil {
		return nil, err
	}
	if err := s.repo.WriteAuditTx(ctx, tx, 0, "candidate_import", requestSource, nil, result, actorID); err != nil {
		return nil, err
	}
	return result, tx.Commit()
}

func (s *Service) firstOutOfScopeDuplicateRow(ctx context.Context, tx *sql.Tx, scope rbac.EffectiveScope, rows []CandidateInput) (int, bool, error) {
	for i, row := range rows {
		duplicateOutOfScope, err := s.duplicateTargetOutOfScope(ctx, tx, scope, row)
		if err != nil {
			return i + 1, false, err
		}
		if duplicateOutOfScope {
			return i + 1, true, nil
		}
	}
	return 0, false, nil
}

func prevalidateImportRows(rows []CandidateInput, scope rbac.EffectiveScope, result *ImportResult) {
	for i, row := range rows {
		if err := validateInput(row); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: i + 1, Reason: err.Error()})
			continue
		}
		if !scope.AllowsAny(row.InstitutionID, row.DepartmentID, row.TeamID) {
			result.Failed++
			result.Errors = append(result.Errors, ImportError{Row: i + 1, Reason: "AUTH_SCOPE_DENIED: row out of allowed data scope"})
			continue
		}
	}
}

func validateInput(input CandidateInput) error {
	if input.Name == "" {
		return errors.New("name is required")
	}
	if input.Phone == "" && input.IDNumber == "" {
		return errors.New("phone or id_number is required")
	}
	return nil
}

func (s *Service) inputToRow(input CandidateInput) (candidateRow, error) {
	phoneEnc := ""
	idEnc := ""
	var err error
	if input.Phone != "" {
		phoneEnc, err = s.encryptor.Encrypt(input.Phone)
		if err != nil {
			return candidateRow{}, err
		}
	}
	if input.IDNumber != "" {
		idEnc, err = s.encryptor.Encrypt(input.IDNumber)
		if err != nil {
			return candidateRow{}, err
		}
	}
	row := candidateRow{
		Name:          input.Name,
		PhoneEnc:      phoneEnc,
		IDNumberEnc:   idEnc,
		Skills:        input.Skills,
		Education:     input.Education,
		Experience:    input.Experience,
		InstitutionID: input.InstitutionID,
		DepartmentID:  input.DepartmentID,
		TeamID:        input.TeamID,
	}
	if input.Phone != "" {
		row.PhoneIdx = security.BuildSecureIndex(input.Phone, s.indexPep)
	}
	if input.IDNumber != "" {
		row.IDNumberIdx = security.BuildSecureIndex(input.IDNumber, s.indexPep)
	}
	if input.PhoneVerified {
		row.PhoneVerifiedAt = sql.NullTime{Time: time.Now(), Valid: true}
	}
	if input.IDNumberVerified {
		row.IDVerifiedAt = sql.NullTime{Time: time.Now(), Valid: true}
	}
	return row, nil
}

func (s *Service) upsertByDeterministicRules(ctx context.Context, tx *sql.Tx, input CandidateInput) (int64, error) {
	row, err := s.inputToRow(input)
	if err != nil {
		return 0, err
	}
	existing, err := s.repo.FindDuplicateTx(ctx, tx, row.PhoneIdx, row.IDNumberIdx)
	if err != nil {
		return 0, err
	}
	if existing == nil {
		id, err := s.repo.CreateTx(ctx, tx, row)
		if err != nil {
			return 0, err
		}
		if err := s.repo.UpsertCustomFieldsTx(ctx, tx, id, input.CustomFields); err != nil {
			return 0, err
		}
		if err := s.repo.UpsertTagsTx(ctx, tx, id, input.Tags); err != nil {
			return 0, err
		}
		return id, nil
	}

	merged := mergeRows(*existing, row)
	if err := s.repo.UpdateTx(ctx, tx, existing.ID, merged); err != nil {
		return 0, err
	}
	if err := s.repo.UpsertCustomFieldsTx(ctx, tx, existing.ID, input.CustomFields); err != nil {
		return 0, err
	}
	if err := s.repo.UpsertTagsTx(ctx, tx, existing.ID, input.Tags); err != nil {
		return 0, err
	}
	return existing.ID, nil
}

func (s *Service) duplicateTargetOutOfScope(ctx context.Context, tx *sql.Tx, scope rbac.EffectiveScope, input CandidateInput) (bool, error) {
	row, err := s.inputToRow(input)
	if err != nil {
		return false, err
	}
	existing, err := s.repo.FindDuplicateTx(ctx, tx, row.PhoneIdx, row.IDNumberIdx)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, nil
	}
	return !scope.AllowsAny(existing.InstitutionID, existing.DepartmentID, existing.TeamID), nil
}

func mergeRows(old candidateRow, incoming candidateRow) candidateRow {
	// Mutable fields: latest non-empty wins (incoming is considered latest).
	if incoming.Name != "" {
		old.Name = incoming.Name
	}
	if incoming.Skills != "" {
		old.Skills = incoming.Skills
	}
	if incoming.Education != "" {
		old.Education = incoming.Education
	}
	if incoming.Experience != "" {
		old.Experience = incoming.Experience
	}
	if incoming.InstitutionID != 0 {
		old.InstitutionID = incoming.InstitutionID
	}
	if incoming.DepartmentID != 0 {
		old.DepartmentID = incoming.DepartmentID
	}
	if incoming.TeamID != 0 {
		old.TeamID = incoming.TeamID
	}

	// Immutable identifiers: earliest verified value wins.
	if !old.PhoneVerifiedAt.Valid {
		if incoming.PhoneEnc != "" {
			old.PhoneEnc = incoming.PhoneEnc
			old.PhoneIdx = incoming.PhoneIdx
		}
		if incoming.PhoneVerifiedAt.Valid {
			old.PhoneVerifiedAt = incoming.PhoneVerifiedAt
		}
	}
	if !old.IDVerifiedAt.Valid {
		if incoming.IDNumberEnc != "" {
			old.IDNumberEnc = incoming.IDNumberEnc
			old.IDNumberIdx = incoming.IDNumberIdx
		}
		if incoming.IDVerifiedAt.Valid {
			old.IDVerifiedAt = incoming.IDVerifiedAt
		}
	}

	old.UpdatedAt = time.Now()
	return old
}

func (s *Service) hydrateCandidates(ctx context.Context, rows []candidateRow) ([]Candidate, error) {
	out := make([]Candidate, 0, len(rows))
	for _, row := range rows {
		phone := ""
		idNum := ""
		if row.PhoneEnc != "" {
			phone, _ = s.encryptor.Decrypt(row.PhoneEnc)
		}
		if row.IDNumberEnc != "" {
			idNum, _ = s.encryptor.Decrypt(row.IDNumberEnc)
		}
		fields, err := s.repo.GetCustomFields(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		tags, err := s.repo.GetTags(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, Candidate{
			ID:             row.ID,
			Name:           row.Name,
			PhoneMasked:    security.MaskPhone(phone),
			IDNumberMasked: security.MaskIDNumber(idNum),
			Skills:         row.Skills,
			Education:      row.Education,
			Experience:     row.Experience,
			InstitutionID:  row.InstitutionID,
			DepartmentID:   row.DepartmentID,
			TeamID:         row.TeamID,
			CustomFields:   fields,
			Tags:           tags,
			UpdatedAt:      row.UpdatedAt,
		})
	}
	return out, nil
}
