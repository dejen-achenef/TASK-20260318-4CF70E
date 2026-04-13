package security

import "testing"

func TestMaskPhone(t *testing.T) {
	if got := MaskPhone("13800138000"); got != "138****8000" {
		t.Fatalf("unexpected phone mask: %s", got)
	}
	if got := MaskPhone("12345"); got != "****" {
		t.Fatalf("short phone should be fully masked, got: %s", got)
	}
}

func TestMaskIDNumber(t *testing.T) {
	if got := MaskIDNumber("110105199001011234"); got != "110********234" {
		t.Fatalf("unexpected id mask: %s", got)
	}
	if got := MaskIDNumber("1234"); got != "******" {
		t.Fatalf("short id should be fully masked, got: %s", got)
	}
}

func TestBuildSecureIndex_DeterministicAndNormalized(t *testing.T) {
	a := BuildSecureIndex("  ABC123 ", "pepper")
	b := BuildSecureIndex("abc123", "pepper")
	if a != b {
		t.Fatalf("secure index should normalize input; got %s vs %s", a, b)
	}
	if len(a) != 64 {
		t.Fatalf("secure index must be sha256 hex (64 chars), got %d", len(a))
	}
}
