package knowledge

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/biz/knowledge"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

type KnowledgeService struct {
	uc  *knowledge.KnowledgeUseCase
	log *logger.Logger
}

// NewKnowledgeService 创建知识库服务
func NewKnowledgeService(uc *knowledge.KnowledgeUseCase, log *logger.Logger) *KnowledgeService {
	return &KnowledgeService{uc: uc, log: log}
}

// Create 创建知识库
// POST /api/knowledge/create
func (s *KnowledgeService) Create(c *gin.Context) {
	var req knowledge.CreateKnowledgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	// 从上下文获取用户ID（假设已通过中间件设置）
	if req.CreatorID == 0 {
		req.CreatorID = getUserIDFromContext(c)
	}

	result, err := s.uc.CreateKnowledge(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// Update 更新知识库
// POST /api/knowledge/update
func (s *KnowledgeService) Update(c *gin.Context) {
	var req knowledge.UpdateKnowledgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	result, err := s.uc.UpdateKnowledge(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// Delete 删除知识库
// POST /api/knowledge/delete
func (s *KnowledgeService) Delete(c *gin.Context) {
	idStr := c.PostForm("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	if err := s.uc.DeleteKnowledge(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "deleted successfully",
	})
}

// Get 获取知识库详情
// POST /api/knowledge/get
func (s *KnowledgeService) Get(c *gin.Context) {
	// 支持 JSON body 和 form data
	var id int64
	if idStr := c.PostForm("id"); idStr != "" {
		var err error
		id, err = strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
			return
		}
	} else {
		var req struct {
			ID int64 `json:"id" form:"id"`
		}
		if err := c.ShouldBind(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
			return
		}
		id = req.ID
	}

	result, err := s.uc.GetKnowledge(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "knowledge not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// List 列出知识库
// POST /api/knowledge/list
func (s *KnowledgeService) List(c *gin.Context) {
	var req knowledge.ListKnowledgeQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	// 默认分页
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	list, total, err := s.uc.ListKnowledge(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":      list,
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// CreateDocument 创建文档
// POST /api/knowledge/document/create
func (s *KnowledgeService) CreateDocument(c *gin.Context) {
	knowledgeIDStr := c.PostForm("knowledge_id")
	knowledgeID, err := strconv.ParseInt(knowledgeIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid knowledge_id"})
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file required"})
		return
	}

	// 读取文件内容
	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to open file"})
		return
	}
	defer f.Close()

	content := make([]byte, file.Size)
	if _, err := f.Read(content); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to read file"})
		return
	}

	req := &knowledge.CreateDocumentRequest{
		KnowledgeID: knowledgeID,
		Filename:     file.Filename,
		Content:     content,
		CreatorID:   getUserIDFromContext(c),
	}

	result, err := s.uc.CreateDocument(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// DeleteDocument 删除文档
// POST /api/knowledge/document/delete
func (s *KnowledgeService) DeleteDocument(c *gin.Context) {
	idStr := c.PostForm("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	if err := s.uc.DeleteDocument(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "deleted successfully",
	})
}

// UpdateDocument 更新文档
// POST /api/knowledge/document/update
func (s *KnowledgeService) UpdateDocument(c *gin.Context) {
	var req knowledge.UpdateDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	result, err := s.uc.UpdateDocument(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// ListDocument 列出文档
// POST /api/knowledge/document/list
func (s *KnowledgeService) ListDocument(c *gin.Context) {
	var req knowledge.ListDocumentQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	list, total, err := s.uc.ListDocument(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":      list,
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// ListSlice 列出切片
// POST /api/knowledge/slice/list
func (s *KnowledgeService) ListSlice(c *gin.Context) {
	var req knowledge.ListSliceQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	list, total, err := s.uc.ListSlice(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":      list,
			"total":     total,
			"page":      req.Page,
			"page_size": req.PageSize,
		},
	})
}

// UpdateSlice 更新切片
// POST /api/knowledge/slice/update
func (s *KnowledgeService) UpdateSlice(c *gin.Context) {
	var req knowledge.UpdateSliceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	result, err := s.uc.UpdateSlice(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// DeleteSlice 删除切片
// POST /api/knowledge/slice/delete
func (s *KnowledgeService) DeleteSlice(c *gin.Context) {
	idStr := c.PostForm("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	if err := s.uc.DeleteSlice(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "deleted successfully",
	})
}

// GetDocumentProgress 获取文档解析进度
// POST /api/knowledge/document/progress/get
func (s *KnowledgeService) GetDocumentProgress(c *gin.Context) {
	idStr := c.PostForm("document_id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid document_id"})
		return
	}

	doc, err := s.uc.GetDocument(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "document not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": knowledge.DocumentProgress{
			DocumentID: doc.ID,
			Status:    getStatusString(doc.Status),
			Progress:  doc.Progress,
			SliceCount: int(doc.SliceCount),
			ErrorMsg:  doc.ErrorMsg,
		},
	})
}

// ResegmentDocument 重新分块文档
// POST /api/knowledge/document/resegment
func (s *KnowledgeService) ResegmentDocument(c *gin.Context) {
	idStr := c.PostForm("document_id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid document_id"})
		return
	}

	// 异步处理
	go func() {
		if err := s.uc.ResegmentDocument(c.Request.Context(), id, nil); err != nil {
			s.log.Errorf("resegment document %d failed: %v", id, err)
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "processing started",
	})
}

// UpdateConfig 更新知识库配置
// POST /api/knowledge/update_config
func (s *KnowledgeService) UpdateConfig(c *gin.Context) {
	var req knowledge.UpdateKnowledgeConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	if err := s.uc.UpdateConfig(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "config updated successfully",
	})
}

// getUserIDFromContext 从上下文获取用户ID
func getUserIDFromContext(c *gin.Context) int64 {
	// 实际应从JWT或Session中获取
	if uid, exists := c.Get("user_id"); exists {
		if id, ok := uid.(int64); ok {
			return id
		}
	}
	return 1 // 默认测试用户
}

// getStatusString 状态值转字符串
func getStatusString(status model.DocumentStatus) string {
	switch status {
	case model.DocumentStatusUploading:
		return "uploading"
	case model.DocumentStatusPending:
		return "pending"
	case model.DocumentStatusParsing:
		return "parsing"
	case model.DocumentStatusChunking:
		return "chunking"
	case model.DocumentStatusIndexed:
		return "indexed"
	case model.DocumentStatusFailed:
		return "failed"
	case model.DocumentStatusPaused:
		return "paused"
	default:
		return "unknown"
	}
}
