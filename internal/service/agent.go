package service

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/biz"
	"github.com/lengyue1084/gin-kit/internal/data"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/llm"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// AgentService Agent服务
type AgentService struct {
	agentUseCase *biz.AgentUseCase
	log          *logger.Logger
}

// NewAgentService 创建Agent服务
func NewAgentService(
	agentUseCase *biz.AgentUseCase,
	log *logger.Logger,
) *AgentService {
	return &AgentService{
		agentUseCase: agentUseCase,
		log:          log,
	}
}

// CreateBotRequest 创建机器人请求
type CreateBotRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	Model       string `json:"model"`
	Avatar      string `json:"avatar"`
	SpaceID     int64  `json:"space_id"`
	CreatorID   int64  `json:"creator_id"`
}

// UpdateBotRequest 更新机器人请求
type UpdateBotRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	Model       string `json:"model"`
	Avatar      string `json:"avatar"`
	Settings    string `json:"settings"`
}

// ListBotRequest 列表查询请求
type ListBotRequest struct {
	SpaceID   int64 `json:"space_id" form:"space_id"`
	CreatorID int64 `json:"creator_id" form:"creator_id"`
	Status    *int  `json:"status" form:"status"`
	Name      string `json:"name" form:"name"`
	Page      int    `json:"page" form:"page,default=1"`
	PageSize  int    `json:"page_size" form:"page_size,default=20"`
}

// CreateBot 创建机器人
func (s *AgentService) CreateBot(c *gin.Context) {
	var req CreateBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	bot := &model.Bot{
		Name:        req.Name,
		Description: req.Description,
		Prompt:      req.Prompt,
		Model:       req.Model,
		Avatar:      req.Avatar,
		SpaceID:     req.SpaceID,
		CreatorID:   req.CreatorID,
		Status:      model.BotStatusDraft,
		Settings:    "{}", // 默认设置，避免 MySQL JSON 字段验证失败
	}

	if err := s.agentUseCase.CreateBot(c.Request.Context(), bot); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "创建失败: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"code": 200,
		"message": "创建成功",
		"data": bot,
	})
}

// UpdateBot 更新机器人
func (s *AgentService) UpdateBot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	bot, err := s.agentUseCase.GetBot(c.Request.Context(), id)
	if err != nil {
		c.JSON(404, gin.H{"code": 404, "message": "机器人不存在"})
		return
	}

	var req UpdateBotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	if req.Name != "" {
		bot.Name = req.Name
	}
	if req.Description != "" {
		bot.Description = req.Description
	}
	if req.Prompt != "" {
		bot.Prompt = req.Prompt
	}
	if req.Model != "" {
		bot.Model = req.Model
	}
	if req.Avatar != "" {
		bot.Avatar = req.Avatar
	}
	if req.Settings != "" {
		bot.Settings = req.Settings
	}

	if err := s.agentUseCase.UpdateBot(c.Request.Context(), bot); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "更新失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "更新成功", "data": bot})
}

// DeleteBot 删除机器人
func (s *AgentService) DeleteBot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	if err := s.agentUseCase.DeleteBot(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "删除失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "删除成功"})
}

// GetBot 获取机器人
func (s *AgentService) GetBot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	bot, err := s.agentUseCase.GetBot(c.Request.Context(), id)
	if err != nil {
		c.JSON(404, gin.H{"code": 404, "message": "机器人不存在"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "data": bot})
}

// ListBots 列出机器人
func (s *AgentService) ListBots(c *gin.Context) {
	var req ListBotRequest
	// 使用 ShouldBind 优先绑定 JSON body，如果没有则使用 query params
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	query := &data.BotQuery{
		SpaceID:   &req.SpaceID,
		CreatorID: &req.CreatorID,
		Status:    req.Status,
		Page:      &req.Page,
		PageSize:  &req.PageSize,
	}
	if req.Name != "" {
		query.Name = &req.Name
	}

	list, total, err := s.agentUseCase.ListBots(c.Request.Context(), query)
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

// PublishBot 发布机器人
func (s *AgentService) PublishBot(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的ID"})
		return
	}

	if err := s.agentUseCase.PublishBot(c.Request.Context(), id); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "发布失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "发布成功"})
}

// CreateConversationRequest 创建对话请求
type CreateConversationRequest struct {
	BotID  int64 `json:"bot_id" binding:"required"`
	UserID int64 `json:"user_id" binding:"required"`
}

// CreateConversation 创建对话
func (s *AgentService) CreateConversation(c *gin.Context) {
	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	conv := &model.Conversation{
		BotID:  req.BotID,
		UserID: req.UserID,
		Title:  "新对话",
		Status: 1,
	}

	if err := s.agentUseCase.CreateConversation(c.Request.Context(), conv); err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "创建失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "message": "创建成功", "data": conv})
}

// ListConversations 列出对话
func (s *AgentService) ListConversations(c *gin.Context) {
	botIDStr := c.Query("bot_id")
	userIDStr := c.Query("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var botID, userID *int64
	if botIDStr != "" {
		id, _ := strconv.ParseInt(botIDStr, 10, 64)
		botID = &id
	}
	if userIDStr != "" {
		id, _ := strconv.ParseInt(userIDStr, 10, 64)
		userID = &id
	}

	query := &data.ConversationQuery{
		BotID:    botID,
		UserID:   userID,
		Page:     &page,
		PageSize: &pageSize,
	}

	list, total, err := s.agentUseCase.ListConversations(c.Request.Context(), query)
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

// ChatRequest 对话请求
type ChatRequest struct {
	Message string `json:"message" binding:"required"`
}

// Chat 对话
func (s *AgentService) Chat(c *gin.Context) {
	convIDStr := c.Param("id")
	convID, err := strconv.ParseInt(convIDStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的对话ID"})
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	resp, err := s.agentUseCase.Chat(c.Request.Context(), convID, req.Message)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "message": "对话失败: " + err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 200, "data": resp})
}

// ChatStream 流式对话 (SSE)
func (s *AgentService) ChatStream(c *gin.Context) {
	convIDStr := c.Param("id")
	convID, err := strconv.ParseInt(convIDStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "无效的对话ID"})
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	// 设置SSE头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Transfer-Encoding", "chunked")

	// TODO: 实现流式LLM调用
	_ = convID // 流式对话功能开发中
	c.JSON(200, gin.H{"code": 200, "message": "流式对话功能开发中"})
}

// InitAgentService 创建Agent服务 (兼容旧接口)
func InitAgentService(llmProvider *llm.OpenAIProvider, log *logger.Logger) *AgentService {
	// 创建临时依赖
	agentUseCase := &biz.AgentUseCase{}
	return NewAgentService(agentUseCase, log)
}
