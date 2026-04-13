package rbac

import "testing"

func TestEffectiveScopeAllowsAny(t *testing.T) {
	scope := NewEffectiveScope()
	scope.Institutions[1] = struct{}{}
	scope.Departments[10] = struct{}{}

	if !scope.AllowsAny(1, 999, 999) {
		t.Fatal("expected institution scope to allow record")
	}
	if !scope.AllowsAny(999, 10, 999) {
		t.Fatal("expected department scope to allow record")
	}
	if scope.AllowsAny(999, 999, 999) {
		t.Fatal("unexpected allow for out-of-scope record")
	}
}

