package service

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/api"
	"github.com/lengyue1084/gin-kit/internal/biz"
	"github.com/lengyue1084/gin-kit/internal/pkg/response"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

type ExampleService struct {
	uc  *biz.ExampleUseCase
	log *logger.Logger
}

// NewExampleService 创建示例服务
func NewExampleService(uc *biz.ExampleUseCase, log *logger.Logger) *ExampleService {
	return &ExampleService{uc: uc, log: log}
}

func (s *ExampleService) List(c *gin.Context) {
	items, err := s.uc.List(c.Request.Context())
	if err != nil {
		s.log.ErrorWithContext(c.Request.Context(), "list examples failed: %v", err)
		response.CustomError(c, http.StatusInternalServerError, "failed to list examples", nil)
		return
	}
	result := make([]*api.ExampleItem, 0, len(items))
	for _, item := range items {
		result = append(result, &api.ExampleItem{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Enabled:     item.Enabled,
		})
	}
	response.Success(c, "", gin.H{"items": result})
}

func (s *ExampleService) Create(c *gin.Context) {
	var req api.CreateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.CustomError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	item, err := s.uc.Create(c.Request.Context(), req.Name, req.Description, req.Enabled)
	if err != nil {
		s.log.ErrorWithContext(c.Request.Context(), "create example failed: %v", err)
		response.CustomError(c, http.StatusInternalServerError, "failed to create example", nil)
		return
	}
	response.Success(c, "created", &api.ExampleItem{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Enabled:     item.Enabled,
	})
}
