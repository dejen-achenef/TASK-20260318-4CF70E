package fileplatform

import (
	"os"
	"path/filepath"
	"testing"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

func TestValidateUploadReferenceShape(t *testing.T) {
	if err := validateUploadReferenceShape("", "", 0); err != nil {
		t.Fatalf("expected empty reference to be valid, got %v", err)
	}
	if err := validateUploadReferenceShape("candidate", "candidate", 10); err != nil {
		t.Fatalf("expected complete reference to be valid, got %v", err)
	}
	if err := validateUploadReferenceShape("qualification", "qualification", 20); err != nil {
		t.Fatalf("expected complete qualification reference to be valid, got %v", err)
	}
	if err := validateUploadReferenceShape("case", "case", 30); err != nil {
		t.Fatalf("expected complete case reference to be valid, got %v", err)
	}
	if err := validateUploadReferenceShape("general", "file", 0); err == nil {
		t.Fatal("expected unsupported partial general/file payload to be rejected")
	}
	if err := validateUploadReferenceShape("candidate", "", 10); err == nil {
		t.Fatal("expected incomplete reference to be rejected")
	}
}

func TestEntityInScopeRejectsUnsupportedType(t *testing.T) {
	svc := &Service{}
	ok, err := svc.entityInScope(nil, nil, "unknown_type", 1, rbac.NewEffectiveScope())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatal("unsupported entity type must be out of scope")
	}
}

func TestValidateFileContentRejectsSpoofedExtension(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fake.pdf")
	if err := os.WriteFile(path, []byte("not-a-pdf"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := validateFileContent(path, "fake.pdf"); err == nil {
		t.Fatal("expected spoofed extension to be rejected")
	}
}

func TestValidateFileContentAcceptsMatchingSignature(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ok.png")
	pngHeader := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}
	if err := os.WriteFile(path, append(pngHeader, []byte("payload")...), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := validateFileContent(path, "ok.png"); err != nil {
		t.Fatalf("expected valid content to pass, got %v", err)
	}
}
