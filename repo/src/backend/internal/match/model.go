package match

type WeightConfig struct {
	SkillsWeight     int `json:"skills_weight"`
	ExperienceWeight int `json:"experience_weight"`
	EducationWeight  int `json:"education_weight"`
}

type CandidateMatchRequest struct {
	Keyword            string       `json:"keyword"`
	Skills             []string     `json:"skills"`
	Education          string       `json:"education"`
	MinExperienceYears int          `json:"min_experience_years"`
	StartTime          string       `json:"start_time"`
	EndTime            string       `json:"end_time"`
	SortBy             string       `json:"sort_by"`
	Weights            WeightConfig `json:"weights"`
}

type PositionMatchRequest struct {
	Keyword            string       `json:"keyword"`
	Skills             []string     `json:"skills"`
	Education          string       `json:"education"`
	ExperienceYears    int          `json:"experience_years"`
	StartTime          string       `json:"start_time"`
	EndTime            string       `json:"end_time"`
	SortBy             string       `json:"sort_by"`
	Weights            WeightConfig `json:"weights"`
}

type MatchResult struct {
	EntityID     int64    `json:"entity_id"`
	Score        int      `json:"score"`
	Reasons      []string `json:"reasons"`
	Name         string   `json:"name"`
	MatchedSkill int      `json:"matched_skill_count"`
}

type CandidateLite struct {
	ID           int64
	Name         string
	Skills       string
	Education    string
	Experience   string
	Institution  int64
	Department   int64
	Team         int64
	UpdatedAtRaw string
}

type PositionLite struct {
	ID                 int64
	Title              string
	SkillsRequired     string
	EducationRequired  string
	MinExperienceYears int
	Institution        int64
	Department         int64
	Team               int64
	UpdatedAtRaw       string
}
