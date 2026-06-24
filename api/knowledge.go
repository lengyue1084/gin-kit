package api

import (
	"time"

	"github.com/lengyue1084/gin-kit/internal/data/model"
)

// KnowledgeCreateReq 创建知识库请求
type KnowledgeCreateReq struct {
	Name        string `json:"name" binding:"required,min=1,max=255"`
	Description string `json:"description"`
	FormatType  int    `json:"format_type"` // 0=text, 1=table, 2=image
	SpaceID     int64  `json:"space_id"`
	IconURI     string `json:"icon_uri"`
}

// KnowledgeCreateResp 创建知识库响应
type KnowledgeCreateResp struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// KnowledgeUpdateReq 更新知识库请求
type KnowledgeUpdateReq struct {
	ID          int64  `json:"id" binding:"required"`
	Name        string `json:"name" binding:"omitempty,min=1,max=255"`
	Description string `json:"description"`
	IconURI     string `json:"icon_uri"`
	Status      int    `json:"status"`
}

// KnowledgeDeleteReq 删除知识库请求
type KnowledgeDeleteReq struct {
	ID int64 `json:"id" binding:"required"`
}

// KnowledgeGetReq 获取知识库详情请求
type KnowledgeGetReq struct {
	ID int64 `json:"id" binding:"required"`
}

// KnowledgeGetResp 获取知识库详情响应
type KnowledgeGetResp struct {
	ID           int64           `json:"id"`
	Name         string          `json:"name"`
	CreatorID    int64           `json:"creator_id"`
	SpaceID      int64           `json:"space_id"`
	Status       int             `json:"status"`
	FormatType   int             `json:"format_type"`
	Description  string          `json:"description"`
	IconURI      string          `json:"icon_uri"`
	DocCount     int64           `json:"doc_count"`
	SliceCount  int64     `json:"slice_count"`
	Config       *KnowledgeConfig `json:"config,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// KnowledgeConfig 知识库配置
type KnowledgeConfig struct {
	EmbeddingModel  string  `json:"embedding_model"`
	EmbeddingDim   int     `json:"embedding_dim"`
	RerankModel    string  `json:"rerank_model"`
	TopK           int     `json:"top_k"`
	MinScore       float64 `json:"min_score"`
	UseRerank      bool    `json:"use_rerank"`
	UseRewrite     bool    `json:"use_rewrite"`
	UseNl2sql      bool    `json:"use_nl2sql"`
	ChunkStrategy  string  `json:"chunk_strategy"`
}

// KnowledgeListReq 知识库列表请求
type KnowledgeListReq struct {
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"page_size" form:"page_size"`
	Keyword  string `json:"keyword" form:"keyword"`
	Status   int    `json:"status" form:"status"`
	SpaceID  int64  `json:"space_id" form:"space_id"`
}

// KnowledgeListResp 知识库列表响应
type KnowledgeListResp struct {
	Total int64                  `json:"total"`
	List  []*KnowledgeListItem   `json:"list"`
}

// KnowledgeListItem 知识库列表项
type KnowledgeListItem struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	CreatorID   int64     `json:"creator_id"`
	SpaceID     int64     `json:"space_id"`
	Status      int       `json:"status"`
	FormatType  int       `json:"format_type"`
	Description string    `json:"description"`
	IconURI     string    `json:"icon_uri"`
	DocCount    int64     `json:"doc_count"`
	SliceCount  int64     `json:"slice_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// KnowledgeUpdateConfigReq 更新知识库配置请求
type KnowledgeUpdateConfigReq struct {
	KnowledgeID    int64   `json:"knowledge_id" binding:"required"`
	EmbeddingModel string  `json:"embedding_model"`
	EmbeddingDim   int     `json:"embedding_dim"`
	RerankModel    string  `json:"rerank_model"`
	ChunkStrategy  string  `json:"chunk_strategy"`
	UseRerank      bool    `json:"use_rerank"`
	UseRewrite     bool    `json:"use_rewrite"`
	MinScore       float64 `json:"min_score"`
	TopK           int     `json:"top_k"`
	UseNl2sql      bool    `json:"use_nl2sql"`
}

// KnowledgeTableSchemaReq 获取知识库表结构请求
type KnowledgeTableSchemaReq struct {
	KnowledgeID int64 `json:"knowledge_id" binding:"required"`
}

// KnowledgeTableSchemaResp 获取知识库表结构响应
type KnowledgeTableSchemaResp struct {
	KnowledgeID   int64              `json:"knowledge_id"`
	TableName     string             `json:"table_name"`
	Columns       []TableColumn      `json:"columns"`
	Indexes       []TableIndex       `json:"indexes"`
	RowCount      int64              `json:"row_count"`
}

// TableColumn 表字段
type TableColumn struct {
	ColumnName string `json:"column_name"`
	DataType   string `json:"data_type"`
	IsNullable string `json:"is_nullable"`
	KeyType    string `json:"key_type"`
}

// TableIndex 表索引
type TableIndex struct {
	IndexName string `json:"index_name"`
	Columns   string `json:"columns"`
	Unique    bool   `json:"unique"`
}

// KnowledgeToListItem 将 Knowledge 模型转换为列表项
func KnowledgeToListItem(m *model.Knowledge) *KnowledgeListItem {
	return &KnowledgeListItem{
		ID:          m.ID,
		Name:        m.Name,
		CreatorID:   m.CreatorID,
		SpaceID:     m.SpaceID,
		Status:      int(m.Status),
		FormatType:  int(m.FormatType),
		Description: m.Description,
		IconURI:     m.IconURI,
		DocCount:    int64(m.DocCount),
		SliceCount:  int64(m.SliceCount),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// KnowledgeToDetailResp 将 Knowledge 模型转换为详情响应
func KnowledgeToDetailResp(m *model.Knowledge, config *model.KnowledgeConfig) *KnowledgeGetResp {
	resp := &KnowledgeGetResp{
		ID:          m.ID,
		Name:        m.Name,
		CreatorID:   m.CreatorID,
		SpaceID:     m.SpaceID,
		Status:      int(m.Status),
		FormatType:  int(m.FormatType),
		Description: m.Description,
		IconURI:     m.IconURI,
		DocCount:    int64(m.DocCount),
		SliceCount:  int64(m.SliceCount),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
	if config != nil {
		resp.Config = &KnowledgeConfig{
			EmbeddingModel: config.EmbeddingModel,
			EmbeddingDim:   config.EmbeddingDim,
			RerankModel:    config.RerankModel,
			ChunkStrategy:  config.ChunkStrategy,
			UseRerank:      config.UseRerank,
			UseRewrite:     config.UseRewrite,
			MinScore:       config.MinScore,
			TopK:           config.TopK,
			UseNl2sql:      config.UseNl2sql,
		}
	}
	return resp
}

// KnowledgeCreateReqToModel 将创建请求转换为数据模型
func KnowledgeCreateReqToModel(req *KnowledgeCreateReq, creatorID int64) *model.Knowledge {
	formatType := model.KnowledgeFormatType(req.FormatType)
	return &model.Knowledge{
		Name:       req.Name,
		CreatorID:  creatorID,
		SpaceID:    req.SpaceID,
		Status:     model.KnowledgeStatusDraft,
		FormatType: formatType,
		Description: req.Description,
	}
}
