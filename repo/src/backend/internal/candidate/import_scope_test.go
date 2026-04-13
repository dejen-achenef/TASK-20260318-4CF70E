package candidate

import (
	"strings"
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestPrevalidateImportRowsRejectsOutOfScope(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[1] = struct{}{}
	result := &ImportResult{}
	rows := []CandidateInput{{
		Name:          "A",
		Phone:         "13800138000",
		InstitutionID: 2,
		DepartmentID:  2,
		TeamID:        2,
	}}
	prevalidateImportRows(rows, scope, result)
	if result.Failed != 1 {
		t.Fatalf("expected 1 failed row, got %d", result.Failed)
	}
	if len(result.Errors) == 0 || !strings.Contains(result.Errors[0].Reason, "AUTH_SCOPE_DENIED") {
		t.Fatalf("expected scope denied reason, got %#v", result.Errors)
	}
}

