package embedding

import "context"

// Embedder 文本向量化接口
type Embedder interface {
	// Embed 生成文本向量
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	// EmbedOne 生成单条文本向量
	EmbedOne(ctx context.Context, text string) ([]float32, error)
	// EmbedBatch 批量嵌入文本
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
	// Dimension 获取向量维度
	Dimension() int
	// GetDimensions 获取向量维度 (兼容)
	GetDimensions() int
	// GetModel 获取模型名称
	GetModel() string
}

// EmbeddingRequest 向量化请求
type EmbeddingRequest struct {
	Model string   `json:"model,omitempty"`
	Input []string `json:"input"`
}

// EmbeddingResponse 向量化响应
type EmbeddingResponse struct {
	Object string         `json:"object"`
	Data   []EmbeddingItem `json:"data"`
	Model  string          `json:"model"`
	Usage  EmbeddingUsage   `json:"usage"`
}

// EmbeddingItem 向量项
type EmbeddingItem struct {
	Object    string    `json:"object"`
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

// EmbeddingUsage 使用量
type EmbeddingUsage struct {
	PromptTokens int `json:"prompt_tokens"`
	TotalTokens  int `json:"total_tokens"`
}
