package knowledge

import (
	"github.com/lengyue1084/gin-kit/internal/data/model"
)

// ============ 知识库请求/响应 ============

// CreateKnowledgeRequest 创建知识库请求
type CreateKnowledgeRequest struct {
	Name        string
	Description string
	CreatorID   int64
	SpaceID     int64
	FormatType  model.KnowledgeFormatType
	IconURI     string
	Config      *model.KnowledgeConfig
}

// UpdateKnowledgeRequest 更新知识库请求
type UpdateKnowledgeRequest struct {
	ID          int64
	Name        string
	Description string
	Status      model.KnowledgeStatus
	IconURI     string
	Config      *model.KnowledgeConfig
}

// UpdateKnowledgeConfigRequest 更新知识库配置请求
type UpdateKnowledgeConfigRequest struct {
	ID     int64
	Config *model.KnowledgeConfig
}

// ListKnowledgeQuery 知识库列表查询
type ListKnowledgeQuery struct {
	CreatorID  int64
	SpaceID    int64
	Status     *model.KnowledgeStatus
	Keyword    string
	Page       int
	PageSize   int
}

// ============ 文档请求/响应 ============

// CreateDocumentRequest 创建文档请求
type CreateDocumentRequest struct {
	KnowledgeID     int64
	Filename        string
	Content         []byte
	FileExtension   model.FileExtension
	CreatorID       int64
	ChunkingStrategy *model.ChunkingStrategy
	ParsingStrategy  *model.ParsingStrategy
}

// ListDocumentQuery 文档列表查询
type ListDocumentQuery struct {
	KnowledgeID int64
	Status     *model.DocumentStatus
	Keyword    string
	Page       int
	PageSize   int
}

// UpdateDocumentRequest 更新文档请求
type UpdateDocumentRequest struct {
	ID           int64
	Name         string
	TableHeaders []string // 表结构列名
}

// ============ 切片请求/响应 ============

// ListSliceQuery 切片列表查询
type ListSliceQuery struct {
	DocumentID  int64
	KnowledgeID int64
	Status     *model.SliceStatus
	Page       int
	PageSize   int
}

// UpdateSliceRequest 更新切片请求
type UpdateSliceRequest struct {
	ID     int64
	Content string
	Status model.SliceStatus
}

// ============ RAG 请求/响应 ============

// SearchRequest 搜索请求
type SearchRequest struct {
	KnowledgeIDs []int64 `json:"knowledge_ids"`
	Query        string  `json:"query"`
	TopK         int     `json:"top_k"`
	MinScore     float64 `json:"min_score"`
	UseRerank    bool    `json:"use_rerank"`
	UseRewrite   bool    `json:"use_rewrite"`
	Filter       map[string]interface{} `json:"filter"`
}

// SearchResponse 搜索响应
type SearchResponse struct {
	Query      string         `json:"query"`
	Results    []SearchResult `json:"results"`
	Total      int            `json:"total"`
	TotalTime  int64          `json:"total_time"`
}

// ============ 审核请求/响应 ============

// CreateReviewRequest 创建审核记录请求
type CreateReviewRequest struct {
	DocumentID     int64
	KnowledgeID    int64
	SliceID        int64
	ReviewerID     int64
	ReviewType     model.ReviewType
	Content        string
	OriginalContent string
}

// MGetReviewRequest 批量获取审核记录请求
type MGetReviewRequest struct {
	DocumentIDs []int64
}

// SaveReviewRequest 保存审核结果请求
type SaveReviewRequest struct {
	ID       int64
	Content  string
	Approved bool
}

// ListReviewQuery 审核列表查询
type ListReviewQuery struct {
	DocumentID  int64
	KnowledgeID int64
	ReviewerID  int64
	ReviewType  *model.ReviewType
	Page        int
	PageSize    int
}

// ApproveReviewRequest 审核通过请求
type ApproveReviewRequest struct {
	ID   int64
	Note string
}

// RejectReviewRequest 审核拒绝请求
type RejectReviewRequest struct {
	ID   int64
	Note string
}

// ============ 解析进度 ============

// DocumentProgress 文档解析进度
type DocumentProgress struct {
	DocumentID int64  `json:"document_id"`
	Status     string `json:"status"`
	Progress   int    `json:"progress"`
	Message    string `json:"message"`
	SliceCount int    `json:"slice_count"`
	ErrorMsg   string `json:"error_msg,omitempty"`
}
