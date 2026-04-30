package data

import (
	"context"

	"github.com/lengyue1084/gin-kit/internal/biz"
	"github.com/lengyue1084/gin-kit/internal/data/database"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

type exampleRepo struct {
	data *database.Data
	log  *logger.Logger
}

func NewExampleRepo(data *database.Data, log *logger.Logger) biz.ExampleRepo {
	return &exampleRepo{data: data, log: log}
}

func (r *exampleRepo) List(ctx context.Context) ([]*model.Example, error) {
	var list []*model.Example
	err := r.data.DB.WithContext(ctx).Order("id DESC").Find(&list).Error
	return list, err
}

func (r *exampleRepo) Create(ctx context.Context, example *model.Example) error {
	return r.data.DB.WithContext(ctx).Create(example).Error
}
