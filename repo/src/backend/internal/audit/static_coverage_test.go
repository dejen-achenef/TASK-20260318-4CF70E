package audit

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve runtime caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(here), "../../../.."))
}

func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatalf("failed to read %s: %v", rel, err)
	}
	return string(content)
}

func TestAuditQueryCoversFeeAndPermissionChangeScopeFilters(t *testing.T) {
	src := readRepoFile(t, "src/backend/internal/audit/service.go")
	needles := []string{
		"LEFT JOIN fees fe",
		"LEFT JOIN user_scopes us",
		"al.entity_type='fee'",
		"al.entity_type='permission_change'",
	}
	for _, needle := range needles {
		if !strings.Contains(src, needle) {
			t.Fatalf("audit query missing required clause: %s", needle)
		}
	}
}

func TestAuditedDomainsUseDynamicRequestSource(t *testing.T) {
	checks := map[string]string{
		"src/backend/internal/candidate/repository.go":  "VALUES ('candidate', ?, ?, ?, ?, ?, ?, NOW())",
		"src/backend/internal/compliance/repository.go": "VALUES ('qualification', ?, 'qualification_create', ?, NULL, ?, ?, NOW())",
		"src/backend/internal/caseflow/repository.go":   "VALUES ('case', ?, ?, ?, ?, ?, ?, NOW())",
		"src/backend/internal/fee/repository.go":        "VALUES ('fee', ?, 'fee_create', ?, NULL, ?, ?, NOW())",
	}
	for file, expected := range checks {
		src := readRepoFile(t, file)
		if !strings.Contains(src, expected) {
			t.Fatalf("expected dynamic source placeholder in %s", file)
		}
	}
}

func TestSnapshotsAreStructuredJSONNotFmtSprint(t *testing.T) {
	targets := []string{
		"src/backend/internal/candidate/repository.go",
		"src/backend/internal/compliance/repository.go",
		"src/backend/internal/caseflow/repository.go",
		"src/backend/internal/fee/repository.go",
	}
	for _, file := range targets {
		src := readRepoFile(t, file)
		if strings.Contains(src, "fmt.Sprint(") {
			t.Fatalf("snapshot serialization must not use fmt.Sprint in %s", file)
		}
	}
}

func TestAuditSourceColumnLengthSupportsTraceability(t *testing.T) {
	src := readRepoFile(t, "src/backend/internal/sql/schema.sql")
	if !strings.Contains(src, "source VARCHAR(255)") {
		t.Fatal("audit_logs.source must support full request traceability values")
	}
}
