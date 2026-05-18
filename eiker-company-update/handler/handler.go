package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	dapr "github.com/dapr/go-sdk/client"
	"github.com/dapr/go-sdk/service/common"
	"github.com/google/uuid"
	"github.com/xiaoyi-claude/eiker-company-update/model"
)

const (
	companyDBAppID = "eiker-company-db"
)

type Handler struct {
	mu    sync.RWMutex
	tasks map[string]*model.TaskInfo
	dapr  dapr.Client
}

func New(daprClient dapr.Client) *Handler {
	return &Handler{
		tasks: make(map[string]*model.TaskInfo),
		dapr:  daprClient,
	}
}

func (h *Handler) CreateTask(ctx context.Context, in *common.InvocationEvent) (out *common.Content, err error) {
	var req model.CreateTaskRequest
	if err := json.Unmarshal(in.Data, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create task request: %w", err)
	}

	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("create task request validation failed: %w", err)
	}

	taskID := uuid.New().String()
	now := time.Now()

	totalRows := len(req.Companies)

	task := &model.TaskInfo{
		TaskID:    taskID,
		Source:    req.Source,
		Status:    model.TaskStatusPending,
		TotalRows: totalRows,
		CreatedAt: now,
		UpdatedAt: now,
		Operator:  req.Operator,
	}

	if err := h.persistTask(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to persist task %s: %w", taskID, err)
	}

	if err := h.dispatchWorkflow(ctx, taskID, &req); err != nil {
		return nil, fmt.Errorf("failed to dispatch workflow for task %s: %w", taskID, err)
	}

	h.mu.Lock()
	h.tasks[taskID] = task
	h.mu.Unlock()

	resp := model.CreateTaskResponse{
		TaskID:    taskID,
		Status:    model.TaskStatusPending,
		CreatedAt: now,
		TotalRows: totalRows,
	}

	respData, err := json.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal create task response: %w", err)
	}

	log.Printf("task created: id=%s, source=%s, total_rows=%d", taskID, req.Source, totalRows)

	return &common.Content{
		Data:        respData,
		ContentType: "application/json",
	}, nil
}

func (h *Handler) QueryTask(ctx context.Context, in *common.InvocationEvent) (out *common.Content, err error) {
	var req model.QueryTaskRequest
	if err := json.Unmarshal(in.Data, &req); err != nil {
		return nil, fmt.Errorf("failed to unmarshal query task request: %w", err)
	}

	if req.TaskID == "" {
		return nil, fmt.Errorf("task_id is required")
	}

	h.mu.RLock()
	task, exists := h.tasks[req.TaskID]
	h.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("%w: %s", model.ErrTaskNotFound, req.TaskID)
	}

	resp := model.QueryTaskResponse{
		Task: *task,
	}

	respData, err := json.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query task response: %w", err)
	}

	return &common.Content{
		Data:        respData,
		ContentType: "application/json",
	}, nil
}

func (h *Handler) persistTask(ctx context.Context, task *model.TaskInfo) error {
	if h.dapr == nil {
		log.Printf("dapr client not available, skipping persistence for task %s", task.TaskID)
		return nil
	}

	payload := map[string]interface{}{
		"task_id":     task.TaskID,
		"source":      task.Source,
		"status":      task.Status,
		"total_rows":  task.TotalRows,
		"operator":    task.Operator,
		"trace_id":    task.WorkflowID,
		"create_time": task.CreatedAt,
		"update_time": task.UpdatedAt,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal persist payload: %w", err)
	}

	content := &dapr.DataContent{
		ContentType: "application/json",
		Data:        payloadBytes,
	}

	_, err = h.dapr.InvokeMethodWithContent(ctx, companyDBAppID, "create-task-main", "post", content)
	if err != nil {
		return fmt.Errorf("invoke create-task-main on %s: %w", companyDBAppID, err)
	}

	return nil
}

func (h *Handler) dispatchWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	if h.dapr == nil {
		log.Printf("dapr client not available, skipping workflow dispatch for task %s", taskID)
		return nil
	}

	switch req.Source {
	case model.TaskSourceBatch:
		return h.startBatchWorkflow(ctx, taskID, req)
	case model.TaskSourceUser:
		return h.startUserWorkflow(ctx, taskID, req)
	case model.TaskSourceBiz:
		return h.startBizWorkflow(ctx, taskID, req)
	case model.TaskSourceCompany:
		return h.startCompanyWorkflow(ctx, taskID, req)
	default:
		return fmt.Errorf("unknown task source: %s", req.Source)
	}
}

func (h *Handler) startBatchWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	log.Printf("starting batch workflow for task %s", taskID)
	return nil
}

func (h *Handler) startUserWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	log.Printf("starting user workflow for task %s", taskID)
	return nil
}

func (h *Handler) startBizWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	log.Printf("starting biz workflow for task %s", taskID)
	return nil
}

func (h *Handler) startCompanyWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	log.Printf("starting company workflow for task %s", taskID)
	return nil
}
