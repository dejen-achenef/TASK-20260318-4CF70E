package match

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"pharma-compliance-platform/src/backend/internal/rbac"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) MatchCandidates(ctx context.Context, scope rbac.EffectiveScope, req CandidateMatchRequest) ([]MatchResult, error) {
	weights := normalizeWeights(req.Weights)
	candidates, err := s.repo.ListCandidatesByScope(ctx, scope, req)
	if err != nil {
		return nil, err
	}
	var out []MatchResult
	for _, c := range candidates {
		score, reasons, matched := scoreCandidate(c, req, weights)
		out = append(out, MatchResult{EntityID: c.ID, Name: c.Name, Score: score, Reasons: reasons, MatchedSkill: matched})
	}
	sortResults(out, req.SortBy)
	return out, nil
}

func (s *Service) MatchPositions(ctx context.Context, scope rbac.EffectiveScope, req PositionMatchRequest) ([]MatchResult, error) {
	weights := normalizeWeights(req.Weights)
	positions, err := s.repo.ListPositionsByScope(ctx, scope, req)
	if err != nil {
		return nil, err
	}
	var out []MatchResult
	for _, p := range positions {
		score, reasons, matched := scorePosition(p, req, weights)
		out = append(out, MatchResult{EntityID: p.ID, Name: p.Title, Score: score, Reasons: reasons, MatchedSkill: matched})
	}
	sortResults(out, req.SortBy)
	return out, nil
}

func (s *Service) RecommendCandidates(ctx context.Context, scope rbac.EffectiveScope, baseID int64) ([]MatchResult, error) {
	baseSet, err := s.repo.ListCandidatesByScope(ctx, scope, CandidateMatchRequest{})
	if err != nil {
		return nil, err
	}
	var base *CandidateLite
	for i := range baseSet {
		if baseSet[i].ID == baseID {
			base = &baseSet[i]
			break
		}
	}
	if base == nil {
		return []MatchResult{}, nil
	}

	var out []MatchResult
	for _, c := range baseSet {
		if c.ID == baseID {
			continue
		}
		score, reasons, matched := overlapScore(splitSet(base.Skills), splitSet(c.Skills), parseYears(base.Experience), parseYears(c.Experience), strings.EqualFold(base.Education, c.Education))
		out = append(out, MatchResult{EntityID: c.ID, Name: c.Name, Score: score, Reasons: reasons, MatchedSkill: matched})
	}
	sortResults(out, "score")
	return trim(out, 20), nil
}

func (s *Service) RecommendPositions(ctx context.Context, scope rbac.EffectiveScope, baseID int64) ([]MatchResult, error) {
	baseSet, err := s.repo.ListPositionsByScope(ctx, scope, PositionMatchRequest{})
	if err != nil {
		return nil, err
	}
	var base *PositionLite
	for i := range baseSet {
		if baseSet[i].ID == baseID {
			base = &baseSet[i]
			break
		}
	}
	if base == nil {
		return []MatchResult{}, nil
	}
	var out []MatchResult
	for _, p := range baseSet {
		if p.ID == baseID {
			continue
		}
		score, reasons, matched := overlapScore(splitSet(base.SkillsRequired), splitSet(p.SkillsRequired), base.MinExperienceYears, p.MinExperienceYears, strings.EqualFold(base.EducationRequired, p.EducationRequired))
		out = append(out, MatchResult{EntityID: p.ID, Name: p.Title, Score: score, Reasons: reasons, MatchedSkill: matched})
	}
	sortResults(out, "score")
	return trim(out, 20), nil
}

func scoreCandidate(c CandidateLite, req CandidateMatchRequest, weights WeightConfig) (int, []string, int) {
	skillSet := splitSet(c.Skills)
	targetSkills := req.Skills
	matchedSkills := 0
	for _, s := range targetSkills {
		if _, ok := skillSet[strings.ToLower(strings.TrimSpace(s))]; ok {
			matchedSkills++
		}
	}
	skillScore := ratioScore(matchedSkills, len(targetSkills))

	years := parseYears(c.Experience)
	expScore := 100
	if req.MinExperienceYears > 0 {
		expScore = clampInt((years*100)/req.MinExperienceYears, 0, 100)
	}

	eduScore := 100
	if req.Education != "" {
		if !strings.EqualFold(strings.TrimSpace(req.Education), strings.TrimSpace(c.Education)) {
			eduScore = 0
		}
	}

	total := weightedScore(skillScore, expScore, eduScore, weights)
	reasons := []string{
		"matched skills: " + strconv.Itoa(matchedSkills) + "/" + strconv.Itoa(len(targetSkills)),
		"experience fit: " + strconv.Itoa(years) + " years vs required " + strconv.Itoa(req.MinExperienceYears),
		"education fit: candidate=" + c.Education + ", required=" + req.Education,
	}
	return total, reasons, matchedSkills
}

func scorePosition(p PositionLite, req PositionMatchRequest, weights WeightConfig) (int, []string, int) {
	skillSet := splitSet(p.SkillsRequired)
	matchedSkills := 0
	for _, s := range req.Skills {
		if _, ok := skillSet[strings.ToLower(strings.TrimSpace(s))]; ok {
			matchedSkills++
		}
	}
	skillScore := ratioScore(matchedSkills, len(req.Skills))

	expScore := 100
	if p.MinExperienceYears > 0 {
		expScore = clampInt((req.ExperienceYears*100)/p.MinExperienceYears, 0, 100)
	}

	eduScore := 100
	if req.Education != "" {
		if !strings.EqualFold(strings.TrimSpace(req.Education), strings.TrimSpace(p.EducationRequired)) {
			eduScore = 0
		}
	}

	total := weightedScore(skillScore, expScore, eduScore, weights)
	reasons := []string{
		"matched skills: " + strconv.Itoa(matchedSkills) + "/" + strconv.Itoa(len(req.Skills)),
		"experience fit: candidate " + strconv.Itoa(req.ExperienceYears) + " years vs position minimum " + strconv.Itoa(p.MinExperienceYears),
		"education fit: candidate=" + req.Education + ", position=" + p.EducationRequired,
	}
	return total, reasons, matchedSkills
}

func overlapScore(base, other map[string]struct{}, yearsA, yearsB int, sameEdu bool) (int, []string, int) {
	intersect := 0
	for key := range base {
		if _, ok := other[key]; ok {
			intersect++
		}
	}
	union := len(base) + len(other) - intersect
	skillScore := ratioScore(intersect, union)
	expDelta := yearsA - yearsB
	if expDelta < 0 {
		expDelta = -expDelta
	}
	expScore := clampInt(100-(expDelta*15), 0, 100)
	eduScore := 0
	if sameEdu {
		eduScore = 100
	}
	total := weightedScore(skillScore, expScore, eduScore, WeightConfig{SkillsWeight: 50, ExperienceWeight: 30, EducationWeight: 20})
	reasons := []string{
		"feature overlap skills: " + strconv.Itoa(intersect),
		"experience distance: " + strconv.Itoa(expDelta) + " years",
		"education similarity: " + strconv.FormatBool(sameEdu),
	}
	return total, reasons, intersect
}

func splitSet(value string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, part := range strings.Split(value, ",") {
		p := strings.ToLower(strings.TrimSpace(part))
		if p != "" {
			out[p] = struct{}{}
		}
	}
	return out
}

func parseYears(value string) int {
	var digits strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return 0
	}
	n, err := strconv.Atoi(digits.String())
	if err != nil {
		return 0
	}
	return n
}

func normalizeWeights(w WeightConfig) WeightConfig {
	if w.SkillsWeight <= 0 && w.ExperienceWeight <= 0 && w.EducationWeight <= 0 {
		return WeightConfig{SkillsWeight: 50, ExperienceWeight: 30, EducationWeight: 20}
	}
	total := w.SkillsWeight + w.ExperienceWeight + w.EducationWeight
	if total == 0 {
		return WeightConfig{SkillsWeight: 50, ExperienceWeight: 30, EducationWeight: 20}
	}
	return WeightConfig{
		SkillsWeight:     (w.SkillsWeight * 100) / total,
		ExperienceWeight: (w.ExperienceWeight * 100) / total,
		EducationWeight:  (w.EducationWeight * 100) / total,
	}
}

func weightedScore(skill, exp, edu int, w WeightConfig) int {
	return clampInt((skill*w.SkillsWeight+exp*w.ExperienceWeight+edu*w.EducationWeight)/100, 0, 100)
}

func ratioScore(hit, total int) int {
	if total <= 0 {
		return 100
	}
	return clampInt((hit*100)/total, 0, 100)
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func sortResults(items []MatchResult, sortBy string) {
	mode := strings.ToLower(strings.TrimSpace(sortBy))
	sort.SliceStable(items, func(i, j int) bool {
		if mode == "name" {
			if items[i].Name == items[j].Name {
				return items[i].EntityID < items[j].EntityID
			}
			return items[i].Name < items[j].Name
		}
		if items[i].Score == items[j].Score {
			return items[i].EntityID < items[j].EntityID
		}
		return items[i].Score > items[j].Score
	})
}

func trim(items []MatchResult, max int) []MatchResult {
	if len(items) <= max {
		return items
	}
	return items[:max]
}
