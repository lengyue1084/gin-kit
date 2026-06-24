package service

import (
	"github.com/google/wire"
	"github.com/lengyue1084/gin-kit/internal/biz/knowledge"
)

// KnowledgeService 知识库服务
type KnowledgeService struct {
	uc *knowledge.KnowledgeUseCase
}

// NewKnowledgeService 创建知识库服务
func NewKnowledgeService(uc *knowledge.KnowledgeUseCase) *KnowledgeService {
	return &KnowledgeService{uc: uc}
}

// ProviderSet 服务依赖集合
var ProviderSet = wire.NewSet(
	NewKnowledgeService,
)
