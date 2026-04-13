package caseflow

type CaseStatus string

const (
	StatusNew        CaseStatus = "new"
	StatusAssigned   CaseStatus = "assigned"
	StatusInProgress CaseStatus = "in_progress"
	StatusResolved   CaseStatus = "resolved"
	StatusClosed     CaseStatus = "closed"
)

type CaseCreateInput struct {
	InstitutionID int64  `json:"institution_id"`
	DepartmentID  int64  `json:"department_id"`
	TeamID        int64  `json:"team_id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	ReporterID    int64  `json:"reporter_id"`
	ReporterName  string `json:"reporter_name"`
}

type CaseAssignInput struct {
	AssigneeUserID int64  `json:"assignee_user_id"`
	AssigneeName   string `json:"assignee_name"`
	Note           string `json:"note"`
}

type CaseStatusInput struct {
	ToStatus string `json:"to_status"`
	Reason   string `json:"reason"`
}

type CaseRecordInput struct {
	RecordType       string `json:"record_type"`
	Note             string `json:"note"`
	AttachmentFileID int64  `json:"attachment_file_id"`
}

type CaseSearchQuery struct {
	Keyword       string `form:"keyword"`
	Status        string `form:"status"`
	InstitutionID int64  `form:"institution_id"`
	StartTime     string `form:"start_time"`
	EndTime       string `form:"end_time"`
}

type CaseLedgerItem struct {
	ID            int64      `json:"id"`
	CaseID        string     `json:"case_id"`
	InstitutionID int64      `json:"institution_id"`
	DepartmentID  int64      `json:"department_id"`
	TeamID        int64      `json:"team_id"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Status        CaseStatus `json:"status"`
	CreatedAt     string     `json:"created_at"`
	UpdatedAt     string     `json:"updated_at"`
}

type CaseAssignment struct {
	AssigneeUserID int64  `json:"assignee_user_id"`
	AssigneeName   string `json:"assignee_name"`
	Note           string `json:"note"`
	CreatedAt      string `json:"created_at"`
}

type CaseStatusHistory struct {
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Reason     string `json:"reason"`
	CreatedAt  string `json:"created_at"`
}

type CaseRecord struct {
	ID         int64  `json:"id"`
	RecordType string `json:"record_type"`
	Note       string `json:"note"`
	CreatedAt  string `json:"created_at"`
}

type CaseAttachment struct {
	RecordID   int64  `json:"record_id"`
	FileID     int64  `json:"file_id"`
	ArchivedAt string `json:"archived_at"`
}

type CaseTimelineEvent struct {
	EventType string `json:"event_type"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
}

type CaseDetail struct {
	CaseLedgerItem
	Assignments   []CaseAssignment    `json:"assignments"`
	StatusHistory []CaseStatusHistory `json:"status_history"`
	Records       []CaseRecord        `json:"records"`
	Attachments   []CaseAttachment    `json:"attachments"`
	Timeline      []CaseTimelineEvent `json:"timeline"`
}

