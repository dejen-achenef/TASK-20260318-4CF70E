package caseflow

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRootFromCaseflowTest(t *testing.T) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve runtime caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(here), "../../../.."))
}

func readFrontendFile(t *testing.T, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRootFromCaseflowTest(t), rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(raw)
}

func TestCasesViewHasSecondaryConfirmations(t *testing.T) {
	src := readFrontendFile(t, "src/frontend/views/CasesView.vue")
	needles := []string{
		`ui.askConfirm("Create Case"`,
		`ui.askConfirm("Assign Case"`,
		`ui.askConfirm("Change Case Status"`,
		`ui.askConfirm("Add Case Record"`,
	}
	for _, needle := range needles {
		if !strings.Contains(src, needle) {
			t.Fatalf("missing confirmation guard: %s", needle)
		}
	}
}

func TestFrontendNoHardcodedScopeDefaults(t *testing.T) {
	files := []string{
		"src/frontend/views/CasesView.vue",
		"src/frontend/views/RecruitmentView.vue",
		"src/frontend/views/ComplianceView.vue",
	}
	for _, rel := range files {
		src := readFrontendFile(t, rel)
		bad := []string{"institution_id: 1", "department_id: 1", "team_id: 1", "|| 1"}
		for _, needle := range bad {
			if strings.Contains(src, needle) {
				t.Fatalf("hardcoded scope default found in %s: %s", rel, needle)
			}
		}
	}
}
