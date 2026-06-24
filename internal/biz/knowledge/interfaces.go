package knowledge

import (
	"context"

	"github.com/lengyue1084/gin-kit/internal/data/model"
)

// ============= Repository Interfaces =============

// KnowledgeRepo 知识库仓储接口
type KnowledgeRepo interface {
	Create(ctx context.Context, knowledge *model.Knowledge) error
	Update(ctx context.Context, knowledge *model.Knowledge) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*model.Knowledge, error)
	List(ctx context.Context, query *ListQuery) ([]*model.Knowledge, int64, error)
	IncrementDocCount(ctx context.Context, id int64, delta int) error
	IncrementSliceCount(ctx context.Context, id int64, delta int) error
}

// DocumentRepo 文档仓储接口
type DocumentRepo interface {
	Create(ctx context.Context, doc *model.Document) error
	Update(ctx context.Context, doc *model.Document) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*model.Document, error)
	List(ctx context.Context, query *DocumentListQuery) ([]*model.Document, int64, error)
	GetByKnowledgeID(ctx context.Context, knowledgeID int64) ([]*model.Document, error)
	UpdateProgress(ctx context.Context, id int64, progress int) error
	UpdateStatus(ctx context.Context, id int64, status model.DocumentStatus) error
}

// SliceRepo 切片仓储接口
type SliceRepo interface {
	Create(ctx context.Context, slice *model.Slice) error
	CreateBatch(ctx context.Context, slices []*model.Slice) error
	Update(ctx context.Context, slice *model.Slice) error
	Delete(ctx context.Context, id int64) error
	DeleteByDocumentID(ctx context.Context, documentID int64) error
	GetByID(ctx context.Context, id int64) (*model.Slice, error)
	List(ctx context.Context, query *SliceListQuery) ([]*model.Slice, int64, error)
	GetByDocumentID(ctx context.Context, documentID int64) ([]*model.Slice, error)
	CountByDocumentID(ctx context.Context, documentID int64) (int64, error)
}

// ============= External Service Interfaces =============

// ParserManager 文档解析管理器接口
type ParserManager interface {
	Parse(ctx context.Context, filename string, content []byte) (*ParseResult, error)
	Chunk(ctx context.Context, text string, strategy *model.ChunkingStrategy) ([]Chunk, error)
}

// Embedder 向量化接口
type Embedder interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	EmbedOne(ctx context.Context, text string) ([]float32, error)
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
	Dimension() int
}

// VectorStore 向量存储接口
type VectorStore interface {
	Search(ctx context.Context, req *VectorSearchRequest) ([]SearchResult, error)
	Insert(ctx context.Context, req *VectorInsertRequest) error
	DeleteByKnowledgeID(ctx context.Context, knowledgeID int64) error
	DeleteByDocumentID(ctx context.Context, documentID int64) error
	DeleteBySliceID(ctx context.Context, sliceID int64) error
}

// MinioClient MinIO客户端接口
type MinioClient interface {
	UploadFromBytes(ctx context.Context, objectName string, data []byte, contentType string) error
	Download(ctx context.Context, objectName string) ([]byte, error)
	Delete(ctx context.Context, objectName string) error
	DeleteWithPrefix(ctx context.Context, prefix string) error
	Copy(ctx context.Context, src, dst string) error
	GenerateObjectName(knowledgeID, documentID int64, filename string) string
}

// ============= Vector Request/Response Types =============

// VectorSearchRequest 向量搜索请求
type VectorSearchRequest struct {
	Vectors      [][]float32
	KnowledgeIDs []int64
	TopK         int
	Filter       map[string]interface{}
}

// VectorInsertRequest 向量插入请求
type VectorInsertRequest struct {
	KnowledgeID int64
	DocumentID  int64
	SliceID     int64
	Content     string
	Vector      []float32
}

// SearchResult 搜索结果
type SearchResult struct {
	SliceID     int64
	DocumentID  int64
	KnowledgeID int64
	Content    string
	Score      float64
	Meta       map[string]string
}

// ============= Parse Result Types =============

// ParseResult 解析结果
type ParseResult struct {
	Text      string
	TableInfo *model.TableInfo
	Images    []ImageInfo
}

// ImageInfo 图片信息
type ImageInfo struct {
	Index     int
	Base64    string
	PageNum   int
	Position  string
}

// Chunk 文本块
type Chunk struct {
	Content  string
	Index    int
	Position string
	Metadata map[string]interface{}
}
