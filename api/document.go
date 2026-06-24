package api

import (
	"time"

	"github.com/lengyue1084/gin-kit/internal/data/model"
)

// DocumentCreateReq 上传文档请求 (multipart/form-data)
type DocumentCreateReq struct {
	KnowledgeID      int64  `form:"knowledge_id" binding:"required"`
	Name              string `form:"name"`
	FileExtension     string `form:"file_extension"`
	ChunkStrategyType int    `form:"chunk_strategy_type"` // 0=默认, 1=自定义, 2=层级
	ChunkSize         int    `form:"chunk_size"`
	ChunkSeparator    string `form:"chunk_separator"`
	ChunkOverlap      int    `form:"chunk_overlap"`
	ChunkLevelDepth   int    `form:"chunk_level_depth"`
}

// DocumentCreateResp 上传文档响应
type DocumentCreateResp struct {
	ID            int64     `json:"id"`
	KnowledgeID   int64     `json:"knowledge_id"`
	Name          string    `json:"name"`
	Status        int       `json:"status"`
	Progress      int       `json:"progress"`
	SliceCount    int64     `json:"slice_count"`
	CharCount     int64     `json:"char_count"`
	CreatedAt     time.Time `json:"created_at"`
}

// DocumentDeleteReq 删除文档请求
type DocumentDeleteReq struct {
	ID int64 `json:"id" binding:"required"`
}

// DocumentListReq 文档列表请求
type DocumentListReq struct {
	KnowledgeID int64 `form:"knowledge_id" binding:"required"`
	Page        int   `form:"page"`
	PageSize    int   `form:"page_size"`
	Status      int   `form:"status"`
}

// DocumentListResp 文档列表响应
type DocumentListResp struct {
	Total int64                `json:"total"`
	List  []*DocumentListItem  `json:"list"`
}

// DocumentListItem 文档列表项
type DocumentListItem struct {
	ID                int64     `json:"id"`
	KnowledgeID      int64     `json:"knowledge_id"`
	Name              string    `json:"name"`
	Type              int       `json:"type"`
	FileExtension     string    `json:"file_extension"`
	Status            int       `json:"status"`
	ErrorMsg          string    `json:"error_msg,omitempty"`
	Progress          int       `json:"progress"`
	SliceCount        int64     `json:"slice_count"`
	CharCount         int64     `json:"char_count"`
	ChunkStrategyType int       `json:"chunk_strategy_type"`
	ChunkSize         int       `json:"chunk_size"`
	ChunkOverlap      int       `json:"chunk_overlap"`
	CreatorID         int64     `json:"creator_id"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// DocumentResegmentReq 重新分块请求
type DocumentResegmentReq struct {
	ID                int64  `json:"id" binding:"required"`
	ChunkStrategyType int    `json:"chunk_strategy_type"`
	ChunkSize         int    `json:"chunk_size"`
	ChunkSeparator    string `json:"chunk_separator"`
	ChunkOverlap      int    `json:"chunk_overlap"`
	ChunkLevelDepth   int    `json:"chunk_level_depth"`
}

// DocumentProgressReq 获取解析进度请求
type DocumentProgressReq struct {
	DocumentIDs []int64 `json:"document_ids" binding:"required"`
}

// DocumentProgressResp 获取解析进度响应
type DocumentProgressResp struct {
	Documents []DocumentProgress `json:"documents"`
}

// DocumentProgress 单个文档进度
type DocumentProgress struct {
	ID       int64  `json:"id"`
	Status   int    `json:"status"`
	Progress int    `json:"progress"`
	ErrorMsg string `json:"error_msg,omitempty"`
}

// DocumentGetReq 获取文档详情请求
type DocumentGetReq struct {
	ID int64 `json:"id" binding:"required"`
}

// DocumentGetResp 获取文档详情响应
type DocumentGetResp struct {
	ID                int64                 `json:"id"`
	KnowledgeID       int64                 `json:"knowledge_id"`
	Name              string                `json:"name"`
	Type              int                   `json:"type"`
	RawContent        string                `json:"raw_content,omitempty"`
	URI               string                `json:"uri"`
	FileExtension     string                `json:"file_extension"`
	Status            int                   `json:"status"`
	ErrorMsg          string                `json:"error_msg,omitempty"`
	ChunkingStrategy  *ChunkingStrategyDTO  `json:"chunking_strategy"`
	ParsingStrategy   *ParsingStrategyDTO    `json:"parsing_strategy"`
	TableInfo         *TableInfoDTO          `json:"table_info,omitempty"`
	SliceCount        int64                 `json:"slice_count"`
	CharCount         int64                 `json:"char_count"`
	Progress          int                   `json:"progress"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`
}

// ChunkingStrategyDTO 分块策略DTO
type ChunkingStrategyDTO struct {
	Type            string `json:"type"`
	ChunkSize       int    `json:"chunk_size"`
	ChunkSeparator  string `json:"chunk_separator"`
	ChunkOverlap    int    `json:"chunk_overlap"`
	ChunkLevelDepth int    `json:"chunk_level_depth"`
}

// ParsingStrategyDTO 解析策略DTO
type ParsingStrategyDTO struct {
	Strategy string                 `json:"strategy"`
	Options  map[string]interface{} `json:"options,omitempty"`
}

// TableInfoDTO 表格信息DTO
type TableInfoDTO struct {
	Headers []string `json:"headers"`
	Rows    int      `json:"rows"`
}

// DocumentToListItem 将 Document 模型转换为列表项
func DocumentToListItem(m *model.Document) *DocumentListItem {
	chunkType := 0
	chunkSize := 512
	chunkOverlap := 50

	if cs, err := m.GetChunkingStrategy(); err == nil && cs != nil {
		switch cs.Type {
		case "custom":
			chunkType = 1
		case "leveled":
			chunkType = 2
		}
		chunkSize = cs.ChunkSize
		chunkOverlap = cs.ChunkOverlap
	}

	return &DocumentListItem{
		ID:                m.ID,
		KnowledgeID:       m.KnowledgeID,
		Name:              m.Name,
		Type:              int(m.Type),
		FileExtension:     string(m.FileExtension),
		Status:            int(m.Status),
		ErrorMsg:          m.ErrorMsg,
		Progress:          m.Progress,
		SliceCount:        m.SliceCount,
		CharCount:         m.CharCount,
		ChunkStrategyType: chunkType,
		ChunkSize:         chunkSize,
		ChunkOverlap:      chunkOverlap,
		CreatorID:         m.CreatorID,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

// DocumentToDetailResp 将 Document 模型转换为详情响应
func DocumentToDetailResp(m *model.Document) *DocumentGetResp {
	resp := &DocumentGetResp{
		ID:          m.ID,
		KnowledgeID: m.KnowledgeID,
		Name:        m.Name,
		Type:        int(m.Type),
		URI:         m.URI,
		Status:      int(m.Status),
		ErrorMsg:    m.ErrorMsg,
		SliceCount:  m.SliceCount,
		CharCount:   m.CharCount,
		Progress:    m.Progress,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}

	// 解析分块策略
	if cs, err := m.GetChunkingStrategy(); err == nil && cs != nil {
		resp.ChunkingStrategy = &ChunkingStrategyDTO{
			Type:            cs.Type,
			ChunkSize:       cs.ChunkSize,
			ChunkSeparator:  cs.ChunkSeparator,
			ChunkOverlap:    cs.ChunkOverlap,
			ChunkLevelDepth: cs.ChunkLevelDepth,
		}
	}

	// 解析解析策略
	if ps, err := m.GetParsingStrategy(); err == nil && ps != nil {
		resp.ParsingStrategy = &ParsingStrategyDTO{
			Strategy: ps.Strategy,
			Options:  ps.Options,
		}
	}

	// 解析表格信息
	if ti, err := m.GetTableInfo(); err == nil && ti != nil {
		resp.TableInfo = &TableInfoDTO{
			Headers: ti.Headers,
			Rows:    ti.Rows,
		}
	}

	return resp
}
