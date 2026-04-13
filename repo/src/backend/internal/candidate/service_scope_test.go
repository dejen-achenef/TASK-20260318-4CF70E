package candidate

import (
	"context"
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestCreateRejectsOutOfScopeInput(t *testing.T) {
	svc := &Service{}
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	_, err := svc.Create(context.Background(), scope, CandidateInput{
		Name:          "Out Scope",
		Phone:         "13800138000",
		InstitutionID: 2,
		DepartmentID:  2,
		TeamID:        2,
	}, 1, "1.1.1.1|/api/v1/candidates|req-1")
	if err == nil {
		t.Fatal("expected out-of-scope create to be rejected")
	}
}

