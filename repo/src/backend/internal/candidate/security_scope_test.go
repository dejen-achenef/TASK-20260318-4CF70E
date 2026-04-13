package candidate

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
	"pharma-compliance-platform/src/backend/internal/security"
)

type candidateRepoStub struct {
	findDuplicate func(phoneIdx, idIdx string) *candidateRow
	beginTxErr    error
}

func (s candidateRepoStub) BeginTx(context.Context) (*sql.Tx, error) { return nil, s.beginTxErr }
func (s candidateRepoStub) ListByScope(context.Context, rbac.EffectiveScope, CandidateListQuery) ([]candidateRow, int, error) {
	return nil, 0, nil
}
func (s candidateRepoStub) GetByIDScoped(context.Context, int64, rbac.EffectiveScope) (*candidateRow, error) {
	return nil, nil
}
func (s candidateRepoStub) GetByIDTx(context.Context, *sql.Tx, int64) (*candidateRow, error) { return nil, nil }
func (s candidateRepoStub) UpdateTx(context.Context, *sql.Tx, int64, candidateRow) error      { return nil }
func (s candidateRepoStub) UpsertCustomFieldsTx(context.Context, *sql.Tx, int64, map[string]string) error {
	return nil
}
func (s candidateRepoStub) UpsertTagsTx(context.Context, *sql.Tx, int64, []string) error { return nil }
func (s candidateRepoStub) WriteAuditTx(context.Context, *sql.Tx, int64, string, string, interface{}, interface{}, int64) error {
	return nil
}
func (s candidateRepoStub) GetCustomFields(context.Context, int64) (map[string]string, error) { return nil, nil }
func (s candidateRepoStub) GetTags(context.Context, int64) ([]string, error)                   { return nil, nil }
func (s candidateRepoStub) FindDuplicateTx(_ context.Context, _ *sql.Tx, phoneIdx, idIdx string) (*candidateRow, error) {
	if s.findDuplicate == nil {
		return nil, nil
	}
	return s.findDuplicate(phoneIdx, idIdx), nil
}
func (s candidateRepoStub) CreateTx(context.Context, *sql.Tx, candidateRow) (int64, error) { return 0, nil }
func (s candidateRepoStub) SoftDeleteTx(context.Context, *sql.Tx, int64) error              { return nil }
func (s candidateRepoStub) WriteImportBatchTx(context.Context, *sql.Tx, string, *ImportResult, int64) error {
	return nil
}

func TestDuplicateTargetOutOfScopeDenied(t *testing.T) {
	svc := &Service{
		repo:      candidateRepoStub{findDuplicate: func(phoneIdx, _ string) *candidateRow { return &candidateRow{ID: 7, PhoneIdx: phoneIdx, InstitutionID: 99, DepartmentID: 99, TeamID: 99} }},
		encryptor: security.NewEncryptor("test-key"),
		indexPep:  "pep",
	}
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	outOfScope, err := svc.duplicateTargetOutOfScope(context.Background(), nil, scope, CandidateInput{
		Name:          "A",
		Phone:         "13800138000",
		InstitutionID: 1,
		DepartmentID:  1,
		TeamID:        1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !outOfScope {
		t.Fatal("expected duplicate target outside scope to be denied")
	}
}

func TestDuplicateTargetInScopeAllowed(t *testing.T) {
	svc := &Service{
		repo:      candidateRepoStub{findDuplicate: func(phoneIdx, _ string) *candidateRow { return &candidateRow{ID: 8, PhoneIdx: phoneIdx, InstitutionID: 1, DepartmentID: 2, TeamID: 3} }},
		encryptor: security.NewEncryptor("test-key"),
		indexPep:  "pep",
	}
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	outOfScope, err := svc.duplicateTargetOutOfScope(context.Background(), nil, scope, CandidateInput{
		Name:          "A",
		Phone:         "13800138001",
		InstitutionID: 1,
		DepartmentID:  2,
		TeamID:        3,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if outOfScope {
		t.Fatal("expected in-scope duplicate target to be allowed")
	}
}

func TestUpdateRejectsScopeReassignmentBeforeRepoAccess(t *testing.T) {
	sentinel := errors.New("repo should not be called")
	svc := &Service{repo: candidateRepoStub{beginTxErr: sentinel}}
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	err := svc.Update(context.Background(), 1, scope, CandidateInput{
		Name:          "bad",
		InstitutionID: 9,
		DepartmentID:  9,
		TeamID:        9,
	}, 1, "src")
	if err != ErrAuthScopeDenied {
		t.Fatalf("expected AUTH_SCOPE_DENIED, got %v", err)
	}
}

func TestUpdateInScopeProceedsPastScopeGate(t *testing.T) {
	sentinel := errors.New("begin tx sentinel")
	svc := &Service{repo: candidateRepoStub{beginTxErr: sentinel}}
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	err := svc.Update(context.Background(), 1, scope, CandidateInput{
		Name:          "ok",
		InstitutionID: 1,
		DepartmentID:  99,
		TeamID:        99,
	}, 1, "src")
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected to pass scope gate and hit repo, got %v", err)
	}
}

func TestImportDuplicatePreflightReturnsFailingRow(t *testing.T) {
	call := 0
	svc := &Service{
		repo: candidateRepoStub{
			findDuplicate: func(_, _ string) *candidateRow {
				call++
				if call == 1 {
					return &candidateRow{InstitutionID: 1, DepartmentID: 1, TeamID: 1}
				}
				return &candidateRow{InstitutionID: 99, DepartmentID: 99, TeamID: 99}
			},
		},
		encryptor: security.NewEncryptor("test-key"),
		indexPep:  "pep",
	}

	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}
	row, denied, err := svc.firstOutOfScopeDuplicateRow(context.Background(), nil, scope, []CandidateInput{
		{Name: "one", Phone: "13800138000", InstitutionID: 1, DepartmentID: 1, TeamID: 1},
		{Name: "two", Phone: "13800138001", InstitutionID: 1, DepartmentID: 1, TeamID: 1},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !denied || row != 2 {
		t.Fatalf("expected row 2 to be denied, got denied=%v row=%d", denied, row)
	}
}
