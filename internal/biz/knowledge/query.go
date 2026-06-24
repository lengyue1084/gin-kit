package knowledge

import (
	"github.com/lengyue1084/gin-kit/internal/data/model"
)

// ============= List Query Types =============

// KnowledgeQuery 知识库查询条件
type KnowledgeQuery struct {
	IDs       []int64
	SpaceID   *int64
	CreatorID *int64
	Status    []model.KnowledgeStatus
	Name      *string
	Query     *string
	Page      *int
	PageSize  *int
}

// DocumentQuery 文档查询条件
type DocumentQuery struct {
	IDs         []int64
	KnowledgeID *int64
	Status      []model.DocumentStatus
	Name        *string
	CreatorID   *int64
	Page        *int
	PageSize    *int
}

// SliceQuery 切片查询条件
type SliceQuery struct {
	IDs         []int64
	DocumentID  *int64
	KnowledgeID *int64
	Status      []model.SliceStatus
	Page        *int
	PageSize    *int
}

// ListQuery 列表查询条件 (兼容)
type ListQuery struct {
	CreatorID int64
	SpaceID   int64
	Status    *model.KnowledgeStatus
	Keyword   string
	Page      int
	PageSize  int
}

// DocumentListQuery 文档列表查询 (兼容)
type DocumentListQuery struct {
	KnowledgeID int64
	Status     *model.DocumentStatus
	Keyword    string
	Page       int
	PageSize   int
}

// SliceListQuery 切片列表查询 (兼容)
type SliceListQuery struct {
	DocumentID  int64
	KnowledgeID int64
	Status     *model.SliceStatus
	Page       int
	PageSize   int
}
