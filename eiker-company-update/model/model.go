package model

import (
	"errors"
	"fmt"
	"time"
)

const (
	MaxFileDataSize  = 50 * 1024 * 1024
	MaxImageDataSize = 10 * 1024 * 1024
)

var (
	ErrTaskNotFound     = errors.New("task not found")
	ErrInvalidSource    = errors.New("invalid task source")
	ErrInvalidOperator  = errors.New("operator is required")
	ErrEmptyData        = errors.New("no data provided for task")
	ErrInvalidCompanies = errors.New("companies array contains invalid entries")
	ErrFileTooLarge     = errors.New("file data exceeds size limit")
	ErrImageTooLarge    = errors.New("image data exceeds size limit")
)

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

func (s TaskSource) IsValid() bool {
	switch s {
	case TaskSourceBatch, TaskSourceUser, TaskSourceBiz, TaskSourceCompany:
		return true
	default:
		return false
	}
}

func (r *CreateTaskRequest) Validate() error {
	if !r.Source.IsValid() {
		return fmt.Errorf("%w: %s", ErrInvalidSource, r.Source)
	}
	if r.Operator == "" {
		return ErrInvalidOperator
	}

	hasData := false
	switch r.Source {
	case TaskSourceBatch, TaskSourceCompany:
		if r.FileData != "" || len(r.Companies) > 0 {
			hasData = true
		}
	case TaskSourceUser:
		if r.ImageData != "" {
			hasData = true
		}
	case TaskSourceBiz:
		if len(r.Companies) > 0 {
			hasData = true
		}
	}

	if !hasData {
		return fmt.Errorf("%w for source %s", ErrEmptyData, r.Source)
	}

	if r.FileData != "" && len(r.FileData) > MaxFileDataSize {
		return fmt.Errorf("%w: %d bytes (max %d)", ErrFileTooLarge, len(r.FileData), MaxFileDataSize)
	}
	if r.ImageData != "" && len(r.ImageData) > MaxImageDataSize {
		return fmt.Errorf("%w: %d bytes (max %d)", ErrImageTooLarge, len(r.ImageData), MaxImageDataSize)
	}

	if len(r.Companies) > 0 {
		for i, c := range r.Companies {
			if c.Name == "" || c.CreditCode == "" || c.LegalRep == "" {
				return fmt.Errorf("%w at index %d", ErrInvalidCompanies, i)
			}
		}
	}

	return nil
}
