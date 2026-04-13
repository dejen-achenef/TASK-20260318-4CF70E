package fee

import (
	"context"
	"errors"
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestFeeInputInScope(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[100] = struct{}{}

	if !feeInputInScope(scope, FeeInput{InstitutionID: 100, DepartmentID: 2, TeamID: 3}) {
		t.Fatal("expected in-scope payload to pass")
	}
	if feeInputInScope(scope, FeeInput{InstitutionID: 200, DepartmentID: 4, TeamID: 5}) {
		t.Fatal("expected out-of-scope payload to fail")
	}
}

type feeRepoStub struct {
	target     *Fee
	updateErr  error
	updateCall int
}

func (s *feeRepoStub) ListByScope(context.Context, rbac.EffectiveScope) ([]Fee, error) { return nil, nil }
func (s *feeRepoStub) Create(context.Context, FeeInput, int64, string) (int64, error)   { return 0, nil }
func (s *feeRepoStub) GetByID(context.Context, int64) (*Fee, error)                      { return s.target, nil }
func (s *feeRepoStub) Update(context.Context, int64, FeeInput, int64, string) error {
	s.updateCall++
	return s.updateErr
}

func TestUpdateRejectsPayloadScopeReassignment(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}
	repo := &feeRepoStub{target: &Fee{InstitutionID: 1, DepartmentID: 1, TeamID: 1}}
	svc := &Service{repo: repo}

	err := svc.Update(context.Background(), scope, 7, FeeInput{
		InstitutionID: 9, DepartmentID: 9, TeamID: 9, FeeType: "service", Amount: 1, Currency: "CNY",
	}, 1, "src")
	if err != ErrAuthScopeDenied {
		t.Fatalf("expected AUTH_SCOPE_DENIED, got %v", err)
	}
	if repo.updateCall != 0 {
		t.Fatal("repo.Update must not be called for out-of-scope payload")
	}
}

func TestUpdateInScopePayloadReachesRepository(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}
	sentinel := errors.New("repo update sentinel")
	repo := &feeRepoStub{
		target:    &Fee{InstitutionID: 1, DepartmentID: 1, TeamID: 1},
		updateErr: sentinel,
	}
	svc := &Service{repo: repo}

	err := svc.Update(context.Background(), scope, 7, FeeInput{
		InstitutionID: 1, DepartmentID: 2, TeamID: 3, FeeType: "service", Amount: 1, Currency: "CNY",
	}, 1, "src")
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected repository path, got %v", err)
	}
	if repo.updateCall != 1 {
		t.Fatalf("expected one update call, got %d", repo.updateCall)
	}
}
