package fileplatform

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func fileplatformRepoRoot(t *testing.T) string {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("failed to resolve runtime caller")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(here), "../../../.."))
}

func fileplatformReadRepoFile(t *testing.T, rel string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(fileplatformRepoRoot(t), rel))
	if err != nil {
		t.Fatalf("failed to read %s: %v", rel, err)
	}
	return string(content)
}

func TestUploadFlowRetainsScopeAndOwnershipGuards(t *testing.T) {
	src := fileplatformReadRepoFile(t, "src/backend/internal/fileplatform/service.go")
	needles := []string{
		"if req.EntityType != \"\" {",
		"ok, err := s.entityInScope(ctx, s.db, req.EntityType, req.EntityID, scope)",
		"if createdBy != actorID {",
		"ok, err := s.entityInScope(ctx, tx, entityType, entityID, scope)",
		"if err := validateFileContent(finalTemp, fileName); err != nil {",
	}
	for _, needle := range needles {
		if !strings.Contains(src, needle) {
			t.Fatalf("missing upload security guard: %s", needle)
		}
	}
}

func TestFrontendUsesSafeUnlinkedUploadPayload(t *testing.T) {
	src := fileplatformReadRepoFile(t, "src/frontend/views/FilesView.vue")
	if !strings.Contains(src, "entity_type: \"\"") || !strings.Contains(src, "module_name: \"\"") {
		t.Fatal("expected frontend upload init to use documented unlinked payload shape")
	}
}
