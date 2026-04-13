package caseflow

import (
	"context"
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestCreateRejectsOutOfScopeInput(t *testing.T) {
	svc := &Service{}
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}

	_, _, err := svc.Create(context.Background(), scope, 1, CaseCreateInput{
		InstitutionID: 2,
		DepartmentID:  2,
		TeamID:        2,
		Title:         "Case",
		Description:   "Desc",
		ReporterID:    1,
		ReporterName:  "rep",
	})
	if err == nil {
		t.Fatal("expected out-of-scope case create to be rejected")
	}
}

