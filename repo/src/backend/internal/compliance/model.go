package compliance

import "time"

type QualificationStatus string

const (
	StatusActive      QualificationStatus = "active"
	StatusSuspended   QualificationStatus = "suspended"
	StatusDeactivated QualificationStatus = "deactivated"
	StatusExpired     QualificationStatus = "expired"
)

type Qualification struct {
	ID            int64               `json:"id"`
	EntityType    string              `json:"entity_type"`
	EntityID      int64               `json:"entity_id"`
	CertificateNo string              `json:"certificate_no"`
	Status        QualificationStatus `json:"status"`
	ValidFrom     time.Time           `json:"valid_from"`
	ValidTo       time.Time           `json:"valid_to"`
	DaysToExpiry  int                 `json:"days_to_expiry"`
	WarningLevel  string              `json:"warning_level"`
	InstitutionID int64               `json:"institution_id"`
	DepartmentID  int64               `json:"department_id"`
	TeamID        int64               `json:"team_id"`
}

type QualificationInput struct {
	EntityType    string              `json:"entity_type"`
	EntityID      int64               `json:"entity_id"`
	CertificateNo string              `json:"certificate_no"`
	Status        QualificationStatus `json:"status"`
	ValidFrom     string              `json:"valid_from"`
	ValidTo       string              `json:"valid_to"`
	InstitutionID int64               `json:"institution_id"`
	DepartmentID  int64               `json:"department_id"`
	TeamID        int64               `json:"team_id"`
}

type RestrictionCheckRequest struct {
	ClientID              int64  `json:"client_id"`
	MedicationID          int64  `json:"medication_id"`
	PurchasedAt           string `json:"purchased_at"`
	PrescriptionAttachment string `json:"prescription_attachment"`
}

type RestrictionCheckResult struct {
	Allowed bool     `json:"allowed"`
	Reasons []string `json:"reasons"`
}

type Alert struct {
	Type      string `json:"type"`
	EntityID  int64  `json:"entity_id"`
	Message   string `json:"message"`
	Severity  string `json:"severity"`
	Highlight string `json:"highlight"`
}
