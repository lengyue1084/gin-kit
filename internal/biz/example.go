package biz

import (
	"context"

	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

type ExampleRepo interface {
	List(ctx context.Context) ([]*model.Example, error)
	Create(ctx context.Context, example *model.Example) error
}

type ExampleUseCase struct {
	repo ExampleRepo
	log  *logger.Logger
}

func NewExampleUseCase(repo ExampleRepo, log *logger.Logger) *ExampleUseCase {
	return &ExampleUseCase{repo: repo, log: log}
}

func (uc *ExampleUseCase) List(ctx context.Context) ([]*model.Example, error) {
	return uc.repo.List(ctx)
}

func (uc *ExampleUseCase) Create(ctx context.Context, name, description string, enabled bool) (*model.Example, error) {
	example := &model.Example{
		Name:        name,
		Description: description,
		Enabled:     enabled,
	}
	if err := uc.repo.Create(ctx, example); err != nil {
		uc.log.ErrorWithContext(ctx, "create example failed: %v", err)
		return nil, err
	}
	return example, nil
}
