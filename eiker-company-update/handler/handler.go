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
	tasks map[string]model.TaskInfo
	dapr  dapr.Client
}

func New(daprClient dapr.Client) *Handler {
	return &Handler{
		tasks: make(map[string]model.TaskInfo),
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

	totalRows := h.calculateTotalRows(&req)

	task := model.TaskInfo{
		TaskID:     taskID,
		Source:     req.Source,
		Status:     model.TaskStatusPending,
		TotalRows:  totalRows,
		CreatedAt:  now,
		UpdatedAt:  now,
		Operator:   req.Operator,
		WorkflowID: req.TraceID,
	}

	h.mu.Lock()
	h.tasks[taskID] = task
	h.mu.Unlock()

	if err := h.persistTask(ctx, &task, &req); err != nil {
		h.mu.Lock()
		delete(h.tasks, taskID)
		h.mu.Unlock()
		return nil, fmt.Errorf("failed to persist task %s: %w", taskID, err)
	}

	if err := h.dispatchWorkflow(ctx, taskID, &req); err != nil {
		return nil, fmt.Errorf("failed to dispatch workflow for task %s: %w", taskID, err)
	}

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
		task, err = h.queryTaskFromDB(ctx, req.TaskID)
		if err != nil {
			return nil, fmt.Errorf("query task %s from db failed: %w", req.TaskID, err)
		}
	}

	resp := model.QueryTaskResponse{
		Task: task,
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

func (h *Handler) calculateTotalRows(req *model.CreateTaskRequest) int {
	if len(req.Companies) > 0 {
		return len(req.Companies)
	}
	if req.FileData != "" {
		return 1
	}
	if req.ImageData != "" {
		return 1
	}
	return 0
}

func (h *Handler) persistTask(ctx context.Context, task *model.TaskInfo, req *model.CreateTaskRequest) error {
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
		"trace_id":    req.TraceID,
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

func (h *Handler) queryTaskFromDB(ctx context.Context, taskID string) (model.TaskInfo, error) {
	if h.dapr == nil {
		return model.TaskInfo{}, fmt.Errorf("%w: %s", model.ErrTaskNotFound, taskID)
	}

	reqBytes, err := json.Marshal(map[string]string{"task_id": taskID})
	if err != nil {
		return model.TaskInfo{}, fmt.Errorf("marshal query db request: %w", err)
	}

	content := &dapr.DataContent{
		ContentType: "application/json",
		Data:        reqBytes,
	}

	resp, err := h.dapr.InvokeMethodWithContent(ctx, companyDBAppID, "query-task-main", "post", content)
	if err != nil {
		return model.TaskInfo{}, fmt.Errorf("%w: %s", model.ErrTaskNotFound, taskID)
	}

	var task model.TaskInfo
	if err := json.Unmarshal(resp, &task); err != nil {
		return model.TaskInfo{}, fmt.Errorf("unmarshal query db response: %w", err)
	}

	h.mu.Lock()
	h.tasks[taskID] = task
	h.mu.Unlock()

	return task, nil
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

	if h.dapr == nil {
		return nil
	}

	input := map[string]interface{}{
		"task_id":   taskID,
		"file_name": req.FileName,
		"file_data": req.FileData,
		"operator":  req.Operator,
		"trace_id":  req.TraceID,
	}

	if err := h.invokeStartWorkflow(ctx, taskID, "company-update-batch-workflow", input); err != nil {
		return fmt.Errorf("start batch workflow for task %s: %w", taskID, err)
	}

	log.Printf("batch workflow started for task %s", taskID)
	return nil
}

func (h *Handler) startUserWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	log.Printf("starting user workflow for task %s", taskID)

	if h.dapr == nil {
		return nil
	}

	input := map[string]interface{}{
		"task_id":    taskID,
		"image_data": req.ImageData,
		"operator":   req.Operator,
		"trace_id":   req.TraceID,
	}

	if err := h.invokeStartWorkflow(ctx, taskID, "company-update-user-workflow", input); err != nil {
		return fmt.Errorf("start user workflow for task %s: %w", taskID, err)
	}

	log.Printf("user workflow started for task %s", taskID)
	return nil
}

func (h *Handler) startBizWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	log.Printf("starting biz workflow for task %s", taskID)

	if h.dapr == nil {
		return nil
	}

	input := map[string]interface{}{
		"task_id":   taskID,
		"companies": req.Companies,
		"operator":  req.Operator,
		"trace_id":  req.TraceID,
	}

	if err := h.invokeStartWorkflow(ctx, taskID, "company-update-biz-workflow", input); err != nil {
		return fmt.Errorf("start biz workflow for task %s: %w", taskID, err)
	}

	log.Printf("biz workflow started for task %s", taskID)
	return nil
}

func (h *Handler) startCompanyWorkflow(ctx context.Context, taskID string, req *model.CreateTaskRequest) error {
	log.Printf("starting company workflow for task %s", taskID)

	if h.dapr == nil {
		return nil
	}

	input := map[string]interface{}{
		"task_id":   taskID,
		"file_name": req.FileName,
		"file_data": req.FileData,
		"operator":  req.Operator,
		"trace_id":  req.TraceID,
	}

	if err := h.invokeStartWorkflow(ctx, taskID, "company-update-company-workflow", input); err != nil {
		return fmt.Errorf("start company workflow for task %s: %w", taskID, err)
	}

	log.Printf("company workflow started for task %s", taskID)
	return nil
}

func (h *Handler) invokeStartWorkflow(ctx context.Context, instanceID, workflowName string, input interface{}) error {
	payload := map[string]interface{}{
		"instance_id": instanceID,
		"workflow_component": "dapr",
		"workflow_name": workflowName,
		"input": input,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal workflow payload: %w", err)
	}

	content := &dapr.DataContent{
		ContentType: "application/json",
		Data:        payloadBytes,
	}

	_, err = h.dapr.InvokeMethodWithContent(ctx, "", "workflows/"+instanceID+"/start", "post", content)
	if err != nil {
		log.Printf("workflow start invocation failed (continuing): %v", err)
	}

	return nil
}
