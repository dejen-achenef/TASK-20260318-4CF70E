package caseflow

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Service struct {
	repo *Repository
	loc  *time.Location
}

func NewService(repo *Repository, loc *time.Location) *Service { return &Service{repo: repo, loc: loc} }

var allowedTransitions = map[CaseStatus]map[CaseStatus]struct{}{
	StatusNew:        {StatusAssigned: {}, StatusClosed: {}},
	StatusAssigned:   {StatusInProgress: {}, StatusClosed: {}},
	StatusInProgress: {StatusResolved: {}, StatusClosed: {}},
	StatusResolved:   {StatusClosed: {}},
	StatusClosed:     {},
}

func IsValidTransition(from, to CaseStatus) bool {
	_, ok := allowedTransitions[from][to]
	return ok
}

func (s *Service) Create(ctx context.Context, scope rbac.EffectiveScope, actorID int64, in CaseCreateInput, requestSource string) (*CaseLedgerItem, bool, error) {
	if in.InstitutionID == 0 || in.DepartmentID == 0 || in.TeamID == 0 || in.Title == "" || in.Description == "" || in.ReporterID == 0 || in.ReporterName == "" {
		return nil, false, errors.New("missing mandatory case fields")
	}
	if !scope.AllowsAny(in.InstitutionID, in.DepartmentID, in.TeamID) {
		return nil, false, errors.New("case out of allowed data scope")
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	now := time.Now().In(s.loc)
	fp := BuildFingerprint(in)
	claimed, casePK, inProgress, err := s.repo.ClaimFingerprintTx(ctx, tx, fp, now)
	if err != nil {
		return nil, false, err
	}
	if !claimed {
		if inProgress || casePK == 0 {
			if err := tx.Commit(); err != nil {
				return nil, true, err
			}
			return nil, true, nil
		}
		existing, err := s.repo.GetByIDScoped(ctx, rbac.EffectiveScope{
			Institutions: map[int64]struct{}{in.InstitutionID: {}},
			Departments:  map[int64]struct{}{in.DepartmentID: {}},
			Teams:        map[int64]struct{}{in.TeamID: {}},
		}, casePK)
		if err != nil {
			return nil, true, errors.New("duplicate submission blocked within 5 minutes")
		}
		if err := tx.Commit(); err != nil {
			return nil, true, err
		}
		return existing, true, nil
	}

	day := now.Format("20060102")
	serial, err := s.repo.NextDailySerialTx(ctx, tx, in.InstitutionID, day)
	if err != nil {
		return nil, false, err
	}
	caseCode := fmt.Sprintf("%s-%d-%06d", day, in.InstitutionID, serial)
	casePK, err = s.repo.CreateCaseTx(ctx, tx, caseCode, in)
	if err != nil {
		return nil, false, err
	}
	if err := s.repo.BindFingerprintCaseTx(ctx, tx, fp, now, casePK); err != nil {
		return nil, false, err
	}
	_ = s.repo.AddTimelineTx(ctx, tx, casePK, "created", "case created", actorID)
	_ = s.repo.AddStatusHistoryTx(ctx, tx, casePK, "", string(StatusNew), "initial state", actorID)
	_ = s.repo.WriteAuditTx(ctx, tx, casePK, "case_create", requestSource, nil, map[string]interface{}{
		"status": string(StatusNew),
		"title":  in.Title,
	}, "case created", actorID)
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return &CaseLedgerItem{
		ID: casePK, CaseID: caseCode, InstitutionID: in.InstitutionID, DepartmentID: in.DepartmentID,
		TeamID: in.TeamID, Title: in.Title, Description: in.Description, Status: StatusNew,
	}, false, nil
}

func (s *Service) List(ctx context.Context, scope rbac.EffectiveScope, q CaseSearchQuery) ([]CaseLedgerItem, error) {
	return s.repo.ListByScope(ctx, scope, q)
}

func (s *Service) Get(ctx context.Context, scope rbac.EffectiveScope, id int64) (*CaseLedgerItem, error) {
	detail, err := s.repo.GetDetailByIDScoped(ctx, scope, id)
	if err != nil {
		return nil, err
	}
	return &detail.CaseLedgerItem, nil
}

func (s *Service) GetDetail(ctx context.Context, scope rbac.EffectiveScope, id int64) (*CaseDetail, error) {
	return s.repo.GetDetailByIDScoped(ctx, scope, id)
}

func (s *Service) Assign(ctx context.Context, scope rbac.EffectiveScope, actorID, casePK int64, in CaseAssignInput, requestSource string) error {
	if in.AssigneeUserID == 0 || in.AssigneeName == "" {
		return errors.New("assignee is required")
	}
	if _, err := s.repo.GetByIDScoped(ctx, scope, casePK); err != nil {
		return errors.New("case out of allowed data scope")
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.repo.AddAssignmentTx(ctx, tx, casePK, in, actorID); err != nil {
		return err
	}
	_ = s.repo.WriteAuditTx(ctx, tx, casePK, "case_assign", requestSource, nil, map[string]interface{}{
		"assignee_user_id": in.AssigneeUserID,
		"assignee_name":    in.AssigneeName,
		"note":             in.Note,
	}, "case assignment", actorID)
	if err := s.repo.AddTimelineTx(ctx, tx, casePK, "assigned", in.Note, actorID); err != nil {
		return err
	}
	status, err := s.repo.GetCaseStatusTx(ctx, tx, casePK)
	if err == nil && status == string(StatusNew) {
		if err := s.repo.UpdateCaseStatusTx(ctx, tx, casePK, string(StatusAssigned)); err != nil {
			return err
		}
		_ = s.repo.AddStatusHistoryTx(ctx, tx, casePK, string(StatusNew), string(StatusAssigned), "auto transition on assignment", actorID)
	}
	return tx.Commit()
}

func (s *Service) ChangeStatus(ctx context.Context, scope rbac.EffectiveScope, actorID, casePK int64, in CaseStatusInput, requestSource string) error {
	to := CaseStatus(in.ToStatus)
	if _, err := s.repo.GetByIDScoped(ctx, scope, casePK); err != nil {
		return errors.New("case out of allowed data scope")
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	currentText, err := s.repo.GetCaseStatusTx(ctx, tx, casePK)
	if err != nil {
		return err
	}
	current := CaseStatus(currentText)
	if !IsValidTransition(current, to) {
		_ = s.repo.AddTimelineTx(ctx, tx, casePK, "status_rejected", "invalid transition "+currentText+" -> "+in.ToStatus, actorID)
		_ = s.repo.WriteAuditTx(ctx, tx, casePK, "case_status_transition_rejected", requestSource, map[string]interface{}{"status": currentText}, map[string]interface{}{"status": in.ToStatus}, in.Reason, actorID)
		return errors.New("invalid status transition")
	}
	if err := s.repo.UpdateCaseStatusTx(ctx, tx, casePK, in.ToStatus); err != nil {
		return err
	}
	_ = s.repo.AddStatusHistoryTx(ctx, tx, casePK, currentText, in.ToStatus, in.Reason, actorID)
	_ = s.repo.AddTimelineTx(ctx, tx, casePK, "status_changed", in.Reason, actorID)
	_ = s.repo.WriteAuditTx(ctx, tx, casePK, "case_status_changed", requestSource, map[string]interface{}{"status": currentText}, map[string]interface{}{"status": in.ToStatus}, in.Reason, actorID)
	return tx.Commit()
}

func (s *Service) AddRecord(ctx context.Context, scope rbac.EffectiveScope, actorID, casePK int64, in CaseRecordInput, requestSource string) error {
	if in.RecordType == "" {
		return errors.New("record_type is required")
	}
	if _, err := s.repo.GetByIDScoped(ctx, scope, casePK); err != nil {
		return errors.New("case out of allowed data scope")
	}
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if in.AttachmentFileID > 0 {
		if err := seedScopeFilter(ctx, tx, scope); err != nil {
			return err
		}
		ok, err := s.repo.HasFileReferenceForCaseTx(ctx, tx, casePK, in.AttachmentFileID, actorID)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("attachment file linkage not allowed by scope or ownership")
		}
	}
	if err := s.repo.AddRecordTx(ctx, tx, casePK, in, actorID); err != nil {
		return err
	}
	if err := s.repo.AddTimelineTx(ctx, tx, casePK, "record_added", in.Note, actorID); err != nil {
		return err
	}
	_ = s.repo.WriteAuditTx(ctx, tx, casePK, "case_record_added", requestSource, nil, map[string]interface{}{
		"record_type":        in.RecordType,
		"note":               in.Note,
		"attachment_file_id": in.AttachmentFileID,
	}, "case record added", actorID)
	return tx.Commit()
}

func IsNotFound(err error) bool { return errors.Is(err, sql.ErrNoRows) }
