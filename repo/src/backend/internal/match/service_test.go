package match

import "testing"

func TestScoreCandidateRangeAndReasons(t *testing.T) {
	score, reasons, _ := scoreCandidate(CandidateLite{
		ID: 1, Name: "A", Skills: "go,sql", Education: "Bachelor", Experience: "3 years",
	}, CandidateMatchRequest{
		Skills:             []string{"go", "gin"},
		Education:          "Bachelor",
		MinExperienceYears: 2,
	}, normalizeWeights(WeightConfig{}))
	if score < 0 || score > 100 {
		t.Fatalf("score out of range: %d", score)
	}
	if len(reasons) < 3 {
		t.Fatalf("expected explainable reasons, got %d", len(reasons))
	}
}

