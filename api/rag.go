package api

// RAGSearchReq RAG检索请求
type RAGSearchReq struct {
	KnowledgeIDs  []int64 `json:"knowledge_ids" binding:"required,min=1"`
	Query         string  `json:"query" binding:"required"`
	TopK          int     `json:"top_k"`
	UseRerank     bool    `json:"use_rerank"`
	UseRewrite    bool    `json:"use_rewrite"`
	MinScore      float32 `json:"min_score"`
	UseNl2sql     bool    `json:"use_nl2sql"`
	DocumentIDs   []int64 `json:"document_ids"`
}

// RAGSearchResp RAG检索响应
type RAGSearchResp struct {
	Query     string       `json:"query"`
	Rewritten string       `json:"rewritten,omitempty"`
	Total     int          `json:"total"`
	Results   []*RAGResult `json:"results"`
}

// RAGResult 单个检索结果
type RAGResult struct {
	SliceID     int64   `json:"slice_id"`
	DocumentID  int64   `json:"document_id"`
	DocumentName string `json:"document_name"`
	Content     string `json:"content"`
	Score       float32 `json:"score"`
	Rank        int     `json:"rank"`
	Metadata    *RAGMetadata `json:"metadata,omitempty"`
}

// RAGMetadata 检索结果元数据
type RAGMetadata struct {
	Title       string `json:"title,omitempty"`
	PageNum     int    `json:"page_num,omitempty"`
	Section     string `json:"section,omitempty"`
	ChunkIndex  int    `json:"chunk_index,omitempty"`
}

// TableQueryReq 自然语言转SQL查询请求
type TableQueryReq struct {
	KnowledgeID int64  `json:"knowledge_id" binding:"required"`
	Query       string `json:"query" binding:"required"`
	Limit       int    `json:"limit"`
}

// TableQueryResp 自然语言转SQL查询响应
type TableQueryResp struct {
	Query       string        `json:"query"`
	SQL         string        `json:"sql"`
	Columns     []string      `json:"columns"`
	Rows        [][]interface{} `json:"rows"`
	RowCount    int           `json:"row_count"`
	ExecTime    int64         `json:"exec_time_ms"`
}

// RAGConfigUpdateReq 更新RAG配置请求
type RAGConfigUpdateReq struct {
	KnowledgeID    int64   `json:"knowledge_id" binding:"required"`
	EmbeddingModel string  `json:"embedding_model"`
	RerankModel    string  `json:"rerank_model"`
	UseRerank      bool    `json:"use_rerank"`
	UseRewrite     bool    `json:"use_rewrite"`
	MinScore       float32 `json:"min_score"`
	TopK           int     `json:"top_k"`
	UseNl2sql      bool    `json:"use_nl2sql"`
}

// RAGConfigGetReq 获取RAG配置请求
type RAGConfigGetReq struct {
	KnowledgeID int64 `json:"knowledge_id" binding:"required"`
}

// RAGConfigGetResp 获取RAG配置响应
type RAGConfigGetResp struct {
	KnowledgeID    int64   `json:"knowledge_id"`
	EmbeddingModel string  `json:"embedding_model"`
	EmbeddingDim   int     `json:"embedding_dim"`
	RerankModel    string  `json:"rerank_model"`
	UseRerank      bool    `json:"use_rerank"`
	UseRewrite     bool    `json:"use_rewrite"`
	MinScore       float32 `json:"min_score"`
	TopK           int     `json:"top_k"`
	UseNl2sql      bool    `json:"use_nl2sql"`
	UseTable       bool    `json:"use_table"`
	UseImage       bool    `json:"use_image"`
}

// RAGTestReq RAG测试请求 (用于调试)
type RAGTestReq struct {
	KnowledgeID int64  `json:"knowledge_id" binding:"required"`
	Query       string `json:"query" binding:"required"`
	TopK        int    `json:"top_k"`
	Mode        string `json:"mode"` // vector, keyword, hybrid
}

// RAGTestResp RAG测试响应
type RAGTestResp struct {
	Query       string           `json:"query"`
	Rewritten   string           `json:"rewritten,omitempty"`
	VectorTime  int64           `json:"vector_time_ms"`
	RerankTime  int64           `json:"rerank_time_ms"`
	TotalTime   int64           `json:"total_time_ms"`
	Results     []*RAGResult    `json:"results"`
}
