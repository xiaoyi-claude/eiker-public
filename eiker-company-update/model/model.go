package model

import "time"

type TaskSource string

const (
	TaskSourceBatch   TaskSource = "BATCH"
	TaskSourceUser    TaskSource = "USER"
	TaskSourceBiz     TaskSource = "BIZ"
	TaskSourceCompany TaskSource = "COMPANY"
)

type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "PENDING"
	TaskStatusInProgress TaskStatus = "IN_PROGRESS"
	TaskStatusSuccess    TaskStatus = "SUCCESS"
	TaskStatusFailed     TaskStatus = "FAILED"
)

type CompanyTriple struct {
	CreditCode string `json:"credit_code"`
	Name       string `json:"name"`
	LegalRep   string `json:"legal_rep"`
}

type CreateTaskRequest struct {
	Source   TaskSource     `json:"source"`
	FileName string         `json:"file_name,omitempty"`
	FileData string         `json:"file_data,omitempty"`
	ImageData string        `json:"image_data,omitempty"`
	Companies []CompanyTriple `json:"companies,omitempty"`
	Operator string         `json:"operator"`
	TraceID  string         `json:"trace_id"`
}

type CreateTaskResponse struct {
	TaskID    string     `json:"task_id"`
	Status    TaskStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	TotalRows int        `json:"total_rows"`
}

type QueryTaskRequest struct {
	TaskID string `json:"task_id"`
}

type TaskInfo struct {
	TaskID       string     `json:"task_id"`
	Source       TaskSource `json:"source"`
	Status       TaskStatus `json:"status"`
	TotalRows    int        `json:"total_rows"`
	SuccessRows  int        `json:"success_rows"`
	FailedRows   int        `json:"failed_rows"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Operator     string     `json:"operator"`
	WorkflowID   string     `json:"workflow_id,omitempty"`
}

type QueryTaskResponse struct {
	Task TaskInfo `json:"task"`
}

type VerifyResult struct {
	Pass    bool   `json:"pass"`
	Message string `json:"message"`
}
