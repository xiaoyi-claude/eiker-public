package handler

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/dapr/go-sdk/service/common"
	"github.com/google/uuid"
	"github.com/xiaoyi-claude/eiker-company-update/model"
)

type Handler struct {
	tasks map[string]*model.TaskInfo
}

func New() *Handler {
	return &Handler{
		tasks: make(map[string]*model.TaskInfo),
	}
}

func (h *Handler) CreateTask(ctx context.Context, in *common.InvocationEvent) (out *common.Content, err error) {
	var req model.CreateTaskRequest
	if err := json.Unmarshal(in.Data, &req); err != nil {
		log.Printf("failed to unmarshal create task request: %v", err)
		return nil, err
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

	h.tasks[taskID] = task

	resp := model.CreateTaskResponse{
		TaskID:    taskID,
		Status:    model.TaskStatusPending,
		CreatedAt: now,
		TotalRows: totalRows,
	}

	respData, err := json.Marshal(resp)
	if err != nil {
		log.Printf("failed to marshal create task response: %v", err)
		return nil, err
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
		log.Printf("failed to unmarshal query task request: %v", err)
		return nil, err
	}

	task, exists := h.tasks[req.TaskID]
	if !exists {
		task = &model.TaskInfo{
			TaskID: req.TaskID,
			Status: model.TaskStatusPending,
		}
	}

	resp := model.QueryTaskResponse{
		Task: *task,
	}

	respData, err := json.Marshal(resp)
	if err != nil {
		log.Printf("failed to marshal query task response: %v", err)
		return nil, err
	}

	return &common.Content{
		Data:        respData,
		ContentType: "application/json",
	}, nil
}
