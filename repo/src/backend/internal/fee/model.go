package fee

type Fee struct {
	ID            int64   `json:"id"`
	InstitutionID int64   `json:"institution_id"`
	DepartmentID  int64   `json:"department_id"`
	TeamID        int64   `json:"team_id"`
	FeeType       string  `json:"fee_type"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Note          string  `json:"note"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type FeeInput struct {
	InstitutionID int64   `json:"institution_id"`
	DepartmentID  int64   `json:"department_id"`
	TeamID        int64   `json:"team_id"`
	FeeType       string  `json:"fee_type"`
	Amount        float64 `json:"amount"`
	Currency      string  `json:"currency"`
	Note          string  `json:"note"`
}

