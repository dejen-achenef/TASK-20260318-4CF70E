package caseflow

import (
	"database/sql"
	"testing"
	"time"
)

func TestIsValidTransition(t *testing.T) {
	cases := []struct {
		from  CaseStatus
		to    CaseStatus
		valid bool
	}{
		{StatusNew, StatusAssigned, true},
		{StatusAssigned, StatusInProgress, true},
		{StatusInProgress, StatusResolved, true},
		{StatusResolved, StatusClosed, true},
		{StatusNew, StatusResolved, false},
		{StatusClosed, StatusAssigned, false},
	}

	for _, tc := range cases {
		got := IsValidTransition(tc.from, tc.to)
		if got != tc.valid {
			t.Fatalf("transition %s -> %s expected %v, got %v", tc.from, tc.to, tc.valid, got)
		}
	}
}

func TestBuildFingerprint_NotActorScopedAndNormalized(t *testing.T) {
	inA := CaseCreateInput{
		InstitutionID: 1, DepartmentID: 2, TeamID: 3,
		Title: "  Drug  Handling ", Description: "Same   Payload", ReporterID: 9, ReporterName: " Alice ",
	}
	inB := CaseCreateInput{
		InstitutionID: 1, DepartmentID: 2, TeamID: 3,
		Title: "drug handling", Description: "same payload", ReporterID: 9, ReporterName: "alice",
	}
	fpA := BuildFingerprint(inA)
	fpB := BuildFingerprint(inB)
	if fpA != fpB {
		t.Fatal("fingerprint should be normalized and actor-independent")
	}
}

func TestResolveClaimedCasePK_NullMeansInProgress(t *testing.T) {
	caseID, inProgress := resolveClaimedCasePK(sql.NullInt64{})
	if caseID != 0 {
		t.Fatalf("expected case id 0, got %d", caseID)
	}
	if !inProgress {
		t.Fatal("expected null claim row to be treated as in-progress")
	}
}

func TestResolveClaimedCasePK_ValidCaseID(t *testing.T) {
	caseID, inProgress := resolveClaimedCasePK(sql.NullInt64{Int64: 77, Valid: true})
	if caseID != 77 {
		t.Fatalf("expected case id 77, got %d", caseID)
	}
	if inProgress {
		t.Fatal("expected bound claim row not to be in-progress")
	}
}

func TestWithinRollingFiveMinuteWindowBoundary(t *testing.T) {
	now := time.Date(2026, 4, 13, 10, 10, 0, 0, time.UTC)
	cases := []struct {
		name     string
		lastSeen time.Time
		want     bool
	}{
		{
			name:     "older than five minutes is out",
			lastSeen: time.Date(2026, 4, 13, 10, 4, 59, 0, time.UTC),
			want:     false,
		},
		{
			name:     "within five minutes is blocked",
			lastSeen: time.Date(2026, 4, 13, 10, 5, 1, 0, time.UTC),
			want:     true,
		},
		{
			name:     "exact lower bound is still within window",
			lastSeen: time.Date(2026, 4, 13, 10, 5, 0, 0, time.UTC),
			want:     true,
		},
	}
	for _, tc := range cases {
		got := withinRollingFiveMinuteWindow(tc.lastSeen, now)
		if got != tc.want {
			t.Fatalf("%s: expected %v, got %v", tc.name, tc.want, got)
		}
	}
}
