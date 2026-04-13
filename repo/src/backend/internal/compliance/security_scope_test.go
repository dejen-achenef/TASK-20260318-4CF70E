package compliance

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestQualificationInputInScope(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	if !qualificationInputInScope(scope, QualificationInput{InstitutionID: 1, DepartmentID: 7, TeamID: 9}) {
		t.Fatal("expected in-scope qualification payload to pass")
	}
	if qualificationInputInScope(scope, QualificationInput{InstitutionID: 2, DepartmentID: 8, TeamID: 10}) {
		t.Fatal("expected cross-scope qualification payload to fail")
	}
}

type complianceRepoStub struct {
	beginTxErr  error
	updateErr   error
	updateCalls int
}

func (s *complianceRepoStub) ListQualificationsByScope(context.Context, rbac.EffectiveScope) ([]qualificationRow, error) {
	return nil, nil
}
func (s *complianceRepoStub) BeginTx(context.Context) (*sql.Tx, error) { return nil, s.beginTxErr }
func (s *complianceRepoStub) CreateQualificationTx(context.Context, *sql.Tx, qualificationRow, int64, string) (int64, error) {
	return 0, nil
}
func (s *complianceRepoStub) QualificationInScope(context.Context, *sql.Tx, int64, rbac.EffectiveScope) (bool, error) {
	return true, nil
}
func (s *complianceRepoStub) UpdateQualificationTx(context.Context, *sql.Tx, int64, qualificationRow, int64, string) error {
	s.updateCalls++
	return s.updateErr
}
func (s *complianceRepoStub) DeactivateQualificationTx(context.Context, *sql.Tx, int64, string, int64, string) error {
	return nil
}
func (s *complianceRepoStub) ClientInScopeTx(context.Context, *sql.Tx, int64, rbac.EffectiveScope) (bool, error) {
	return false, nil
}
func (s *complianceRepoStub) ResolveMedicationRule(context.Context, int64) (*medicationRule, error) {
	return nil, nil
}
func (s *complianceRepoStub) CountRecentPurchasesTx(context.Context, *sql.Tx, int64, int64, time.Time) (int, error) {
	return 0, nil
}
func (s *complianceRepoStub) LogRestrictionCheckTx(context.Context, *sql.Tx, RestrictionCheckRequest, RestrictionCheckResult, int64) error {
	return nil
}
func (s *complianceRepoStub) InsertPurchaseTx(context.Context, *sql.Tx, RestrictionCheckRequest) error { return nil }
func (s *complianceRepoStub) UpsertAlertTx(context.Context, *sql.Tx, Alert) error                        { return nil }
func (s *complianceRepoStub) ListAlertsByScope(context.Context, rbac.EffectiveScope) ([]Alert, error)    { return nil, nil }
func (s *complianceRepoStub) AutoDeactivateExpiredTx(context.Context, *sql.Tx, time.Time) ([]int64, error) {
	return nil, nil
}
func (s *complianceRepoStub) ListRestrictionRules(context.Context) ([]medicationRule, error) { return nil, nil }
func (s *complianceRepoStub) ReconcileRestrictionViolationsTx(context.Context, *sql.Tx, time.Time) error {
	return nil
}

func TestUpdateQualificationRejectsCrossScopePayload(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}
	repo := &complianceRepoStub{beginTxErr: errors.New("should not begin tx")}
	svc := &Service{repo: repo, loc: time.UTC}

	err := svc.UpdateQualification(context.Background(), scope, 7, QualificationInput{
		EntityType: "client", EntityID: 1, CertificateNo: "C", ValidFrom: "2026-01-01T00:00:00Z", ValidTo: "2026-12-01T00:00:00Z",
		InstitutionID: 9, DepartmentID: 9, TeamID: 9,
	}, 1, "src")
	if err == nil || err.Error() != "AUTH_SCOPE_DENIED" {
		t.Fatalf("expected AUTH_SCOPE_DENIED, got %v", err)
	}
}

func TestUpdateQualificationInScopeProceedsPastScopeGate(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}
	sentinel := errors.New("begin tx sentinel")
	repo := &complianceRepoStub{beginTxErr: sentinel}
	svc := &Service{repo: repo, loc: time.UTC}

	err := svc.UpdateQualification(context.Background(), scope, 7, QualificationInput{
		EntityType: "client", EntityID: 1, CertificateNo: "C", ValidFrom: "2026-01-01T00:00:00Z", ValidTo: "2026-12-01T00:00:00Z",
		InstitutionID: 1, DepartmentID: 9, TeamID: 9,
	}, 1, "src")
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected request to pass scope gate and hit repository, got %v", err)
	}
}

func TestValidateMedicationRuleExists(t *testing.T) {
	if err := validateMedicationRuleExists(nil); err == nil {
		t.Fatal("expected unknown medication error for missing rule")
	}
	if err := validateMedicationRuleExists(&medicationRule{ID: 1, Name: "valid"}); err != nil {
		t.Fatalf("expected valid rule to pass, got %v", err)
	}
}
