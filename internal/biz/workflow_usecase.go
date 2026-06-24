package biz

import (
	"context"
	"encoding/json"
	"time"

	"github.com/lengyue1084/gin-kit/internal/data"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// WorkflowUseCase 工作流用例
type WorkflowUseCase struct {
	workflowRepo data.WorkflowRepo
	logRepo     data.WorkflowLogRepo
	log         *logger.Logger
}

// NewWorkflowUseCase 创建工作流用例
func NewWorkflowUseCase(
	workflowRepo data.WorkflowRepo,
	logRepo data.WorkflowLogRepo,
	log *logger.Logger,
) *WorkflowUseCase {
	return &WorkflowUseCase{
		workflowRepo: workflowRepo,
		logRepo:      logRepo,
		log:          log,
	}
}

// CreateWorkflow 创建工作流
func (uc *WorkflowUseCase) CreateWorkflow(ctx context.Context, wf *model.Workflow) error {
	// 验证并处理图结构（如果提供）
	if wf.Graph != "" && wf.Graph != "{}" {
		var graph model.WorkflowGraph
		if err := json.Unmarshal([]byte(wf.Graph), &graph); err != nil {
			return err
		}
		if len(graph.Nodes) == 0 {
			// 空图但有效的JSON，使用默认空结构
			wf.Graph = `{"nodes":[],"edges":[]}`
		}
	} else {
		// 提供有效的默认空图结构
		wf.Graph = `{"nodes":[],"edges":[]}`
	}

	// 验证并处理变量配置
	if wf.Variables == "" || wf.Variables == "{}" || wf.Variables == "[]" {
		wf.Variables = "[]"
	}

	return uc.workflowRepo.Create(ctx, wf)
}

// UpdateWorkflow 更新工作流
func (uc *WorkflowUseCase) UpdateWorkflow(ctx context.Context, wf *model.Workflow) error {
	// 验证并处理图结构（如果提供）
	if wf.Graph != "" && wf.Graph != "{}" {
		var graph model.WorkflowGraph
		if err := json.Unmarshal([]byte(wf.Graph), &graph); err != nil {
			return err
		}
		if len(graph.Nodes) == 0 {
			wf.Graph = `{"nodes":[],"edges":[]}`
		}
	} else {
		wf.Graph = `{"nodes":[],"edges":[]}`
	}

	// 验证并处理变量配置
	if wf.Variables == "" || wf.Variables == "{}" || wf.Variables == "[]" {
		wf.Variables = "[]"
	}

	return uc.workflowRepo.Update(ctx, wf)
}

// DeleteWorkflow 删除工作流
func (uc *WorkflowUseCase) DeleteWorkflow(ctx context.Context, id int64) error {
	return uc.workflowRepo.Delete(ctx, id)
}

// GetWorkflow 获取工作流
func (uc *WorkflowUseCase) GetWorkflow(ctx context.Context, id int64) (*model.Workflow, error) {
	return uc.workflowRepo.GetByID(ctx, id)
}

// ListWorkflows 列出工作流
func (uc *WorkflowUseCase) ListWorkflows(ctx context.Context, query *data.WorkflowQuery) ([]*model.Workflow, int64, error) {
	return uc.workflowRepo.List(ctx, query)
}

// PublishWorkflow 发布工作流
func (uc *WorkflowUseCase) PublishWorkflow(ctx context.Context, id int64) error {
	wf, err := uc.workflowRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	wf.Status = model.WorkflowStatusPublished
	now := time.Now()
	wf.PublishedAt = &now
	wf.Version++
	return uc.workflowRepo.Update(ctx, wf)
}

// ExecuteWorkflow 执行工作流
func (uc *WorkflowUseCase) ExecuteWorkflow(ctx context.Context, workflowID int64, input map[string]interface{}, userID int64) (*model.WorkflowLog, error) {
	wf, err := uc.workflowRepo.GetByID(ctx, workflowID)
	if err != nil {
		return nil, err
	}

	if wf.Status != model.WorkflowStatusPublished {
		return nil, nil
	}

	// 创建执行日志
	execLog := &model.WorkflowLog{
		WorkflowID: workflowID,
		Version:    wf.Version,
		Status:     model.WorkflowLogStatusRunning,
		ExecutedBy: userID,
	}

	inputJSON, _ := json.Marshal(input)
	execLog.Input = string(inputJSON)

	if err := uc.logRepo.Create(ctx, execLog); err != nil {
		return nil, err
	}

	// TODO: 实现工作流执行引擎
	// 这里可以异步执行，简化版本直接标记为成功
	execLog.Status = model.WorkflowLogStatusSuccess
	execLog.Duration = 100 // 模拟执行时间

	output := map[string]interface{}{
		"result": "工作流执行成功",
		"input":  input,
	}
	outputJSON, _ := json.Marshal(output)
	execLog.Output = string(outputJSON)

	if err := uc.logRepo.Update(ctx, execLog); err != nil {
		return nil, err
	}

	return execLog, nil
}

// GetWorkflowLogs 获取工作流执行日志
func (uc *WorkflowUseCase) GetWorkflowLogs(ctx context.Context, query *data.WorkflowLogQuery) ([]*model.WorkflowLog, int64, error) {
	return uc.logRepo.List(ctx, query)
}
