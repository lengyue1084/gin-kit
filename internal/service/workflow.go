package service

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/biz"
	"github.com/lengyue1084/gin-kit/internal/data"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// WorkflowService 工作流服务
type WorkflowService struct {
	workflowUseCase *biz.WorkflowUseCase
	log             *logger.Logger
}

// NewWorkflowService 创建工作流服务
func NewWorkflowService(
	workflowUseCase *biz.WorkflowUseCase,
	log *logger.Logger,
) *WorkflowService {
	return &WorkflowService{
		workflowUseCase: workflowUseCase,
		log:             log,
	}
}

// CreateWorkflowRequest 创建工作流请求
type CreateWorkflowRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Graph       string `json:"graph"`
	Variables   string `json:"variables"`
	SpaceID     int64  `json:"space_id"`
	CreatorID   int64  `json:"creator_id"`
}

// UpdateWorkflowRequest 更新工作流请求
type UpdateWorkflowRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Graph       string `json:"graph"`
	Variables   string `json:"variables"`
}

// ListWorkflowRequest 列表查询请求
type ListWorkflowRequest struct {
	SpaceID   int64  `form:"space_id"`
	CreatorID int64  `form:"creator_id"`
	Status    *int   `form:"status"`
	Name      string `form:"name"`
	Page      int    `form:"page,default=1"`
	PageSize  int    `form:"page_size,default=20"`
}

// CreateWorkflow 创建工作流
func (s *WorkflowService) CreateWorkflow(c *gin.Context) {
	var req CreateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	wf := &model.Workflow{
		Name:        req.Name,
		Description: req.Description,
		Graph:       req.Graph,
		Variables:   req.Variables,
		SpaceID:     req.SpaceID,
		CreatorID:   req.CreatorID,
		Status:      model.WorkflowStatusDraft,
	}

	if err := s.workflowUseCase.CreateWorkflow(c.Request.Context(), wf); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "创建失败: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "创建成功", "data": wf})
}

// UpdateWorkflow 更新工作流
func (s *WorkflowService) UpdateWorkflow(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	wf, err := s.workflowUseCase.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		c.JSON(404, gin.H{"code": 404, "message": "工作流不存在"})
		return
	}

	var req UpdateWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	if req.Name != "" {
		wf.Name = req.Name
	}
	if req.Description != "" {
		wf.Description = req.Description
	}
	if req.Graph != "" {
		wf.Graph = req.Graph
	}
	if req.Variables != "" {
		wf.Variables = req.Variables
	}

	if err := s.workflowUseCase.UpdateWorkflow(c.Request.Context(), wf); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "更新成功", "data": wf})
}

// DeleteWorkflow 删除工作流
func (s *WorkflowService) DeleteWorkflow(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	if err := s.workflowUseCase.DeleteWorkflow(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "删除失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "删除成功"})
}

// GetWorkflow 获取工作流
func (s *WorkflowService) GetWorkflow(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	wf, err := s.workflowUseCase.GetWorkflow(c.Request.Context(), id)
	if err != nil {
		c.JSON(404, gin.H{"code": 404, "message": "工作流不存在"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "data": wf})
}

// ListWorkflows 列出工作流
func (s *WorkflowService) ListWorkflows(c *gin.Context) {
	var req ListWorkflowRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	query := &data.WorkflowQuery{
		SpaceID:   &req.SpaceID,
		CreatorID: &req.CreatorID,
		Status:    req.Status,
		Page:      &req.Page,
		PageSize:  &req.PageSize,
	}
	if req.Name != "" {
		query.Name = &req.Name
	}

	list, total, err := s.workflowUseCase.ListWorkflows(c.Request.Context(), query)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(200, gin.H{
		"code": 200,
		"data": gin.H{
			"list":  list,
			"total": total,
			"page":  req.Page,
			"size":  req.PageSize,
		},
	})
}

// PublishWorkflow 发布工作流
func (s *WorkflowService) PublishWorkflow(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	if err := s.workflowUseCase.PublishWorkflow(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "发布失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "发布成功"})
}

// ExecuteWorkflowRequest 执行工作流请求
type ExecuteWorkflowRequest struct {
	Input map[string]interface{} `json:"input"`
}

// ExecuteWorkflow 执行工作流
func (s *WorkflowService) ExecuteWorkflow(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	var req ExecuteWorkflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.Input = make(map[string]interface{})
	}

	// 从JWT获取用户ID (简化处理)
	userID := int64(1)

	result, err := s.workflowUseCase.ExecuteWorkflow(c.Request.Context(), id, req.Input, userID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "执行失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "data": result})
}

// ListWorkflowLogs 列出执行日志
func (s *WorkflowService) ListWorkflowLogs(c *gin.Context) {
	workflowIDStr := c.Query("workflow_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var workflowID *int64
	if workflowIDStr != "" {
		id, _ := strconv.ParseInt(workflowIDStr, 10, 64)
		workflowID = &id
	}

	query := &data.WorkflowLogQuery{
		WorkflowID: workflowID,
		Page:       &page,
		PageSize:   &pageSize,
	}

	list, total, err := s.workflowUseCase.GetWorkflowLogs(c.Request.Context(), query)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "查询失败"})
		return
	}

	c.JSON(200, gin.H{
		"code": 200,
		"data": gin.H{
			"list":  list,
			"total": total,
			"page":  page,
			"size":  pageSize,
		},
	})
}
