package fee

import (
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestFeeInScope(t *testing.T) {
	scope := rbac.NewEffectiveScope()
	scope.Institutions[100] = struct{}{}

	inScope := Fee{InstitutionID: 100, DepartmentID: 1, TeamID: 1}
	outScope := Fee{InstitutionID: 200, DepartmentID: 2, TeamID: 2}

	if !feeInScope(scope, inScope) {
		t.Fatal("expected fee in scope to be allowed")
	}
	if feeInScope(scope, outScope) {
		t.Fatal("expected fee out of scope to be denied")
	}
}
