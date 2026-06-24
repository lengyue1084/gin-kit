package biz

import (
	"context"

	"github.com/google/wire"
	"github.com/lengyue1084/gin-kit/internal/biz/knowledge"
)

// Transaction 事务接口
type Transaction interface {
	ExecTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// ProviderSet 业务层提供者
var ProviderSet = wire.NewSet(
	knowledge.NewKnowledgeUseCase,
	knowledge.NewDocumentUseCase,
	knowledge.NewRAGUseCase,
	knowledge.NewParserAdapter,
)
