package candidate

import "time"

type Candidate struct {
	ID             int64             `json:"id"`
	Name           string            `json:"name"`
	PhoneMasked    string            `json:"phone"`
	IDNumberMasked string            `json:"id_number"`
	Skills         string            `json:"skills"`
	Education      string            `json:"education"`
	Experience     string            `json:"experience"`
	InstitutionID  int64             `json:"institution_id"`
	DepartmentID   int64             `json:"department_id"`
	TeamID         int64             `json:"team_id"`
	CustomFields   map[string]string `json:"custom_fields"`
	Tags           []string          `json:"tags"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type CandidateInput struct {
	Name             string            `json:"name"`
	Phone            string            `json:"phone"`
	IDNumber         string            `json:"id_number"`
	Skills           string            `json:"skills"`
	Education        string            `json:"education"`
	Experience       string            `json:"experience"`
	InstitutionID    int64             `json:"institution_id"`
	DepartmentID     int64             `json:"department_id"`
	TeamID           int64             `json:"team_id"`
	CustomFields     map[string]string `json:"custom_fields"`
	Tags             []string          `json:"tags"`
	PhoneVerified    bool              `json:"phone_verified"`
	IDNumberVerified bool              `json:"id_number_verified"`
}

type CandidateListQuery struct {
	Keyword    string `form:"keyword"`
	Skills     string `form:"skills"`
	Education  string `form:"education"`
	Experience string `form:"experience"`
	StartTime  string `form:"start_time"`
	EndTime    string `form:"end_time"`
	SortBy     string `form:"sort_by"`
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}

type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type CandidateListResult struct {
	Items      []Candidate `json:"items"`
	Pagination Pagination  `json:"pagination"`
}

type MergeRequest struct {
	PrimaryCandidateID int64 `json:"primary_candidate_id"`
	MergeCandidateID   int64 `json:"merge_candidate_id"`
}

type ImportResult struct {
	Total   int           `json:"total"`
	Success int           `json:"success"`
	Failed  int           `json:"failed"`
	Errors  []ImportError `json:"errors"`
}

type ImportError struct {
	Row    int    `json:"row"`
	Reason string `json:"reason"`
}
