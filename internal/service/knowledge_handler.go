package service

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/api"
	"github.com/lengyue1084/gin-kit/internal/biz/knowledge"
	"github.com/lengyue1084/gin-kit/internal/data/model"
)

// Create 创建知识库
func (s *KnowledgeService) Create(c *gin.Context) {
	var req api.KnowledgeCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: 从认证中间件获取用户ID
	creatorID := int64(1)

	bizReq := &knowledge.CreateKnowledgeRequest{
		Name:        req.Name,
		Description: req.Description,
		CreatorID:   creatorID,
		SpaceID:     req.SpaceID,
		FormatType:  model.KnowledgeFormatType(req.FormatType),
		IconURI:     req.IconURI,
	}

	k, err := s.uc.CreateKnowledge(c.Request.Context(), bizReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, api.KnowledgeCreateResp{
		ID:        k.ID,
		Name:      k.Name,
		CreatedAt: k.CreatedAt,
	})
}

// Update 更新知识库
func (s *KnowledgeService) Update(c *gin.Context) {
	var req api.KnowledgeUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bizReq := &knowledge.UpdateKnowledgeRequest{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		IconURI:     req.IconURI,
		Status:      model.KnowledgeStatus(req.Status),
	}

	k, err := s.uc.UpdateKnowledge(c.Request.Context(), bizReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, k)
}

// Delete 删除知识库
func (s *KnowledgeService) Delete(c *gin.Context) {
	var req api.KnowledgeDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := s.uc.DeleteKnowledge(c.Request.Context(), req.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// Get 获取知识库详情
func (s *KnowledgeService) Get(c *gin.Context) {
	var req api.KnowledgeGetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	k, err := s.uc.GetKnowledge(c.Request.Context(), req.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	// 解析配置
	var config *model.KnowledgeConfig
	if k.Config != "" {
		json.Unmarshal([]byte(k.Config), &config)
	}

	c.JSON(http.StatusOK, api.KnowledgeToDetailResp(k, config))
}

// List 列出知识库
func (s *KnowledgeService) List(c *gin.Context) {
	var req api.KnowledgeListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := &knowledge.ListKnowledgeQuery{
		CreatorID: int64(1), // TODO: 从认证中间件获取
		SpaceID:   req.SpaceID,
		Keyword:   req.Keyword,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}
	if req.Status > 0 {
		status := model.KnowledgeStatus(req.Status)
		query.Status = &status
	}

	list, total, err := s.uc.ListKnowledge(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	items := make([]*api.KnowledgeListItem, len(list))
	for i, k := range list {
		items[i] = api.KnowledgeToListItem(k)
	}

	c.JSON(http.StatusOK, api.KnowledgeListResp{
		Total: total,
		List:  items,
	})
}

// UpdateConfig 更新知识库配置
func (s *KnowledgeService) UpdateConfig(c *gin.Context) {
	var req api.KnowledgeUpdateConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 构建配置对象
	config := &model.KnowledgeConfig{
		EmbeddingModel: req.EmbeddingModel,
		EmbeddingDim:   req.EmbeddingDim,
		RerankModel:    req.RerankModel,
		ChunkStrategy:  req.ChunkStrategy,
		UseRerank:      req.UseRerank,
		UseRewrite:     req.UseRewrite,
		MinScore:       req.MinScore,
		TopK:           req.TopK,
		UseNl2sql:      req.UseNl2sql,
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to marshal config"})
		return
	}

	// 获取知识库并更新配置
	k, err := s.uc.GetKnowledge(c.Request.Context(), req.KnowledgeID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "knowledge not found"})
		return
	}

	k.Config = string(configJSON)
	if _, err := s.uc.UpdateKnowledge(c.Request.Context(), &knowledge.UpdateKnowledgeRequest{
		ID:     k.ID,
		Config: config,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "updated"})
}
