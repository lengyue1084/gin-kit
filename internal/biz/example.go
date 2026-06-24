package biz

import (
	"context"

	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// ExampleRepo 示例仓储接口
type ExampleRepo interface {
	List() ([]*model.Example, error)
	Create(example *model.Example) error
}

// ExampleUseCase 示例用例
type ExampleUseCase struct {
	repo ExampleRepo
	log  *logger.Logger
}

// NewExampleUseCase 创建示例用例
func NewExampleUseCase(repo ExampleRepo, log *logger.Logger) *ExampleUseCase {
	return &ExampleUseCase{repo: repo, log: log}
}

// List 获取示例列表
func (uc *ExampleUseCase) List(ctx context.Context) ([]*model.Example, error) {
	return uc.repo.List()
}

// Create 创建示例
func (uc *ExampleUseCase) Create(ctx context.Context, name, description string, enabled bool) (*model.Example, error) {
	example := &model.Example{
		Name:        name,
		Description: description,
		Enabled:     enabled,
	}
	if err := uc.repo.Create(example); err != nil {
		uc.log.Error("create example failed: %v", err)
		return nil, err
	}
	return example, nil
}
