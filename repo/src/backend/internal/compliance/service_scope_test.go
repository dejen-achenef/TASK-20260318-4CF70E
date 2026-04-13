package compliance

import (
	"context"
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestCreateQualificationRejectsOutOfScopeInput(t *testing.T) {
	svc := &Service{}
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	_, err := svc.CreateQualification(context.Background(), scope, QualificationInput{
		EntityType:    "client",
		EntityID:      1,
		CertificateNo: "CERT-1",
		ValidFrom:     "2026-01-01T00:00:00Z",
		ValidTo:       "2026-12-31T00:00:00Z",
		InstitutionID: 2,
		DepartmentID:  2,
		TeamID:        2,
	}, 1, "1.1.1.1|/api/v1/qualifications|req-1")
	if err == nil {
		t.Fatal("expected out-of-scope qualification create to be rejected")
	}
}

