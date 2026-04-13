package fileplatform

import (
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
