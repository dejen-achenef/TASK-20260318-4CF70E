package caseflow

import "testing"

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
