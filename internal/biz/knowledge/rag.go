package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lengyue1084/gin-kit/pkg/embedding"
	"github.com/lengyue1084/gin-kit/pkg/llm"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// RAGUseCase RAG检索用例
type RAGUseCase struct {
	embedder    embedding.Embedder
	llmProvider llm.Provider
	vectorStore VectorStore
	sliceRepo   SliceRepo
	log         *logger.Logger
}

// NewRAGUseCase 创建RAG用例
func NewRAGUseCase(
	embedder embedding.Embedder,
	llmProvider llm.Provider,
	vectorStore VectorStore,
	sliceRepo SliceRepo,
	log *logger.Logger,
) *RAGUseCase {
	return &RAGUseCase{
		embedder:    embedder,
		llmProvider: llmProvider,
		vectorStore: vectorStore,
		sliceRepo:   sliceRepo,
		log:         log,
	}
}

// Search 检索
func (uc *RAGUseCase) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	startTime := time.Now()
	query := req.Query

	// 1. 查询改写 (可选)
	if req.UseRewrite && uc.llmProvider != nil {
		rewrittenQuery, err := uc.rewriteQuery(ctx, query)
		if err != nil {
			uc.log.Warnf("query rewrite failed, using original: %v", err)
		} else {
			query = rewrittenQuery
		}
	}

	// 2. 向量检索
	topK := req.TopK
	if topK <= 0 {
		topK = 10
	}

	// 生成查询向量
	queryVector, err := uc.embedder.EmbedOne(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// 检索向量
	searchResults, err := uc.vectorStore.Search(ctx, &VectorSearchRequest{
		Vectors:      [][]float32{queryVector},
		KnowledgeIDs: req.KnowledgeIDs,
		TopK:         topK * 2, // 多检索一些用于重排序
		Filter:       req.Filter,
	})
	if err != nil {
		return nil, fmt.Errorf("vector search failed: %w", err)
	}

	var results []SearchResult

	// 3. 重排序 (可选)
	if req.UseRerank && len(searchResults) > 0 {
		rerankedResults, err := uc.rerank(ctx, query, searchResults)
		if err != nil {
			uc.log.Warnf("rerank failed, using original order: %v", err)
			results = searchResults
		} else {
			results = rerankedResults
		}
	} else {
		results = searchResults
	}

	// 4. 过滤和限制结果数
	filteredResults := make([]SearchResult, 0)
	for _, r := range results {
		if req.MinScore > 0 && r.Score < req.MinScore {
			continue
		}
		filteredResults = append(filteredResults, r)
		if len(filteredResults) >= topK {
			break
		}
	}

	return &SearchResponse{
		Query:     req.Query,
		Results:   filteredResults,
		Total:     len(filteredResults),
		TotalTime: time.Since(startTime).Milliseconds(),
	}, nil
}

// rewriteQuery 查询改写
func (uc *RAGUseCase) rewriteQuery(ctx context.Context, query string) (string, error) {
	systemPrompt := `你是一个查询改写专家。请将用户的查询改写为更适合检索的版本。
改写要求：
1. 保持原意
2. 扩展同义词
3. 补充可能的变体
4. 去除口语化表达

直接返回改写后的查询，不要有多余的解释。`

	messages := []llm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: query},
	}

	resp, err := uc.llmProvider.Chat(ctx, &llm.ChatRequest{
		Messages:    messages,
		Temperature: 0.3,
		MaxTokens:   500,
	})
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return query, nil
	}

	return resp.Choices[0].Message.Content, nil
}

// rerank 重排序
func (uc *RAGUseCase) rerank(ctx context.Context, query string, results []SearchResult) ([]SearchResult, error) {
	// 简单的相关性评分重排序
	// 实际生产环境应使用专门的Rerank模型（如Cohere）
	systemPrompt := `你是一个相关性评分专家。请评估每个文档片段与查询的相关程度。
评分标准：
- 9-10分：高度相关，直接回答查询
- 7-8分：相关，包含部分答案
- 4-6分：部分相关，需要结合其他信息
- 1-3分：不相关

请按以下JSON格式返回评分结果，不要有多余的解释：
[
  {"id": 1, "score": 8.5},
  {"id": 2, "score": 7.2}
]`

	// 构建文档内容
	var docContents string
	for i, r := range results {
		docContents += fmt.Sprintf("【文档%d ID:%d】\n%s\n\n", i+1, r.SliceID, r.Content)
	}

	messages := []llm.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("查询：%s\n\n%s", query, docContents)},
	}

	resp, err := uc.llmProvider.Chat(ctx, &llm.ChatRequest{
		Messages:    messages,
		Temperature: 0,
		MaxTokens:   2000,
	})
	if err != nil {
		return nil, err
	}

	if len(resp.Choices) == 0 {
		return results, nil
	}

	// 解析评分结果
	var scores []struct {
		ID    int64   `json:"id"`
		Score float64 `json:"score"`
	}

	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &scores); err != nil {
		// 评分解析失败，返回原始结果
		return results, nil
	}

	// 构建ID到评分的映射
	scoreMap := make(map[int64]float64)
	for _, s := range scores {
		scoreMap[s.ID] = s.Score
	}

	// 按新评分排序
	reranked := make([]SearchResult, len(results))
	copy(reranked, results)

	// 更新分数
	for i := range reranked {
		if score, ok := scoreMap[reranked[i].SliceID]; ok {
			reranked[i].Score = score
		}
	}

	// 按分数降序排列
	for i := 0; i < len(reranked)-1; i++ {
		for j := i + 1; j < len(reranked); j++ {
			if reranked[j].Score > reranked[i].Score {
				reranked[i], reranked[j] = reranked[j], reranked[i]
			}
		}
	}

	return reranked, nil
}
