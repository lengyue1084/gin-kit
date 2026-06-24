package data

import (
	"github.com/lengyue1084/gin-kit/internal/data/database"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// ExampleRepo 消息仓储接口 (在 biz 包定义)
type ExampleRepo interface {
	List() ([]*model.Example, error)
	Create(example *model.Example) error
}

// exampleRepo 实现 ExampleRepo 接口
type exampleRepo struct {
	data *database.Data
	log  *logger.Logger
}

func NewExampleRepo(data *database.Data, log *logger.Logger) ExampleRepo {
	return &exampleRepo{data: data, log: log}
}

func (r *exampleRepo) List() ([]*model.Example, error) {
	var list []*model.Example
	err := r.data.DB.Order("id DESC").Find(&list).Error
	return list, err
}

func (r *exampleRepo) Create(example *model.Example) error {
	return r.data.DB.Create(example).Error
}
