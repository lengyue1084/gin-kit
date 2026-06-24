package knowledge

import (
	"context"

	"github.com/lengyue1084/gin-kit/internal/data/vector"
)

// embedderAdapter Embedder适配器 - 将 data.vector.Embedder 适配为 biz.Embedder
type embedderAdapter struct {
	embedder vector.Embedder
}

// NewEmbedderAdapter 创建Embedder适配器
func NewEmbedderAdapter(embedder vector.Embedder) Embedder {
	return &embedderAdapter{embedder: embedder}
}

// Embed 文本向量化
func (a *embedderAdapter) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	return a.embedder.Embed(ctx, texts)
}

// EmbedOne 单条文本向量化
func (a *embedderAdapter) EmbedOne(ctx context.Context, text string) ([]float32, error) {
	vectors, err := a.embedder.Embed(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, nil
	}
	return vectors[0], nil
}

// EmbedBatch 批量向量化
func (a *embedderAdapter) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	return a.embedder.Embed(ctx, texts)
}

// Dimension 获取向量维度
func (a *embedderAdapter) Dimension() int {
	return a.embedder.Dimensions()
}

// vectorStoreAdapter 向量存储适配器 - 将 data.vector.VectorStore 适配为 biz.VectorStore
type vectorStoreAdapter struct {
	store vector.VectorStore
}

// NewVectorStoreAdapter 创建向量存储适配器
func NewVectorStoreAdapter(store vector.VectorStore) VectorStore {
	return &vectorStoreAdapter{store: store}
}

// Search 搜索
func (a *vectorStoreAdapter) Search(ctx context.Context, req *VectorSearchRequest) ([]SearchResult, error) {
	if len(req.Vectors) == 0 {
		return nil, nil
	}

	// 使用第一个向量搜索
	searchReq := &vector.SearchRequest{
		CollectionName: "knowledge",
		Vector:        req.Vectors[0],
		TopK:          req.TopK,
		Filters:       buildVectorFilter(req.KnowledgeIDs),
	}

	results, err := a.store.Search(ctx, searchReq)
	if err != nil {
		return nil, err
	}

	var searchResults []SearchResult
	for _, r := range results {
		searchResults = append(searchResults, SearchResult{
			SliceID:  parseSliceID(r.Meta["slice_id"]),
			DocumentID: parseDocID(r.Meta["document_id"]),
			KnowledgeID: parseKnowledgeID(r.Meta["knowledge_id"]),
			Content: r.Text,
			Score:   float64(r.Score),
			Meta:    r.Meta,
		})
	}

	return searchResults, nil
}

// Insert 插入向量
func (a *vectorStoreAdapter) Insert(ctx context.Context, req *VectorInsertRequest) error {
	meta := map[string]string{
		"knowledge_id": formatKnowledgeID(req.KnowledgeID),
		"document_id":  formatDocID(req.DocumentID),
		"slice_id":     formatSliceID(req.SliceID),
		"content":      req.Content,
	}

	insertReq := &vector.InsertRequest{
		CollectionName: "knowledge",
		ID:             formatSliceID(req.SliceID),
		Vector:         req.Vector,
		Text:           req.Content,
		Meta:           meta,
	}

	return a.store.Insert(ctx, insertReq)
}

// DeleteByKnowledgeID 根据知识库ID删除
func (a *vectorStoreAdapter) DeleteByKnowledgeID(ctx context.Context, knowledgeID int64) error {
	return a.store.DeleteByFilter(ctx, &vector.DeleteByFilterRequest{
		CollectionName: "knowledge",
		Filter:        "knowledge_id == " + formatKnowledgeID(knowledgeID),
	})
}

// DeleteByDocumentID 根据文档ID删除
func (a *vectorStoreAdapter) DeleteByDocumentID(ctx context.Context, documentID int64) error {
	return a.store.DeleteByFilter(ctx, &vector.DeleteByFilterRequest{
		CollectionName: "knowledge",
		Filter:        "document_id == " + formatDocID(documentID),
	})
}

// DeleteBySliceID 根据切片ID删除
func (a *vectorStoreAdapter) DeleteBySliceID(ctx context.Context, sliceID int64) error {
	return a.store.Delete(ctx, &vector.DeleteRequest{
		CollectionName: "knowledge",
		ID:             formatSliceID(sliceID),
	})
}

// 辅助函数
func buildVectorFilter(knowledgeIDs []int64) string {
	if len(knowledgeIDs) == 0 {
		return ""
	}
	filter := "knowledge_id in ["
	for i, id := range knowledgeIDs {
		if i > 0 {
			filter += ", "
		}
		filter += formatKnowledgeID(id)
	}
	filter += "]"
	return filter
}

func parseSliceID(s string) int64 {
	var id int64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			id = id*10 + int64(c-'0')
		}
	}
	return id
}

func parseDocID(s string) int64 {
	var id int64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			id = id*10 + int64(c-'0')
		}
	}
	return id
}

func parseKnowledgeID(s string) int64 {
	var id int64
	for _, c := range s {
		if c >= '0' && c <= '9' {
			id = id*10 + int64(c-'0')
		}
	}
	return id
}

func formatSliceID(id int64) string {
	return "slice_" + formatInt64(id)
}

func formatDocID(id int64) string {
	return "doc_" + formatInt64(id)
}

func formatKnowledgeID(id int64) string {
	return formatInt64(id)
}

func formatInt64(id int64) string {
	if id == 0 {
		return "0"
	}
	var result []byte
	for id > 0 {
		result = append([]byte{byte('0' + id%10)}, result...)
		id /= 10
	}
	return string(result)
}
