package knowledge

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/biz/knowledge"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// ReviewService 审核服务
type ReviewService struct {
	uc  *knowledge.KnowledgeUseCase
	log *logger.Logger
}

// NewReviewService 创建审核服务
func NewReviewService(uc *knowledge.KnowledgeUseCase, log *logger.Logger) *ReviewService {
	return &ReviewService{uc: uc, log: log}
}

// CreateReview 创建审核记录
// POST /api/knowledge/review/create
func (s *ReviewService) CreateReview(c *gin.Context) {
	var req knowledge.CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	req.ReviewerID = getUserIDFromContext(c)

	result, err := s.uc.CreateReview(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}

// MGetReview 批量获取审核记录
// POST /api/knowledge/review/mget
func (s *ReviewService) MGetReview(c *gin.Context) {
	var req knowledge.MGetReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	result, err := s.uc.MGetReview(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list": result,
		},
	})
}

// SaveReview 保存审核结果
// POST /api/knowledge/review/save
func (s *ReviewService) SaveReview(c *gin.Context) {
	var req knowledge.SaveReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	if err := s.uc.SaveReview(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "review saved successfully",
	})
}

// ListReview 列出审核记录
// POST /api/knowledge/review/list
func (s *ReviewService) ListReview(c *gin.Context) {
	var req knowledge.ListReviewQuery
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

	list, total, err := s.uc.ListReview(c.Request.Context(), &req)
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

// ApproveReview 审核通过
// POST /api/knowledge/review/approve
func (s *ReviewService) ApproveReview(c *gin.Context) {
	idStr := c.PostForm("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	note := c.PostForm("note")

	if err := s.uc.ApproveReview(c.Request.Context(), id, note); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "review approved",
	})
}

// RejectReview 审核拒绝
// POST /api/knowledge/review/reject
func (s *ReviewService) RejectReview(c *gin.Context) {
	idStr := c.PostForm("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	note := c.PostForm("note")

	if err := s.uc.RejectReview(c.Request.Context(), id, note); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "review rejected",
	})
}
