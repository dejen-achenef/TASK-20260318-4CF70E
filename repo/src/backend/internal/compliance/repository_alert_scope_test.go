package compliance

import (
	"strings"
	"testing"
)

func TestListAlertsByScopeSQLDoesNotLeakGlobalRestrictionRules(t *testing.T) {
	if strings.Contains(listAlertsByScopeSQL, "restriction_rule_active") {
		t.Fatal("scoped alerts query must not include global restriction_rule_active")
	}
	if !strings.Contains(listAlertsByScopeSQL, "qualification_expired") {
		t.Fatal("scoped alerts query should include qualification_expired")
	}
	if !strings.Contains(listAlertsByScopeSQL, "restriction_violation") {
		t.Fatal("scoped alerts query should include restriction_violation")
	}
}
