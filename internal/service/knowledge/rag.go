package knowledge

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/biz/knowledge"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// RAGService RAG检索服务
type RAGService struct {
	ragUseCase *knowledge.RAGUseCase
	log        *logger.Logger
}

// NewRAGService 创建RAG服务
func NewRAGService(ragUseCase *knowledge.RAGUseCase, log *logger.Logger) *RAGService {
	return &RAGService{ragUseCase: ragUseCase, log: log}
}

// Search RAG检索
// POST /api/rag/search
func (s *RAGService) Search(c *gin.Context) {
	var req knowledge.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request: " + err.Error()})
		return
	}

	// 默认参数
	if req.TopK <= 0 {
		req.TopK = 10
	}
	if req.MinScore <= 0 {
		req.MinScore = 0.3
	}

	result, err := s.ragUseCase.Search(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": result,
	})
}
