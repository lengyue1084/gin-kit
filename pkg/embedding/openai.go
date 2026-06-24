package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/lengyue1084/gin-kit/internal/conf"
)

// OpenAIEmbedder OpenAI文本向量化器
type OpenAIEmbedder struct {
	apiKey      string
	baseURL     string
	model       string
	dimensions  int
	httpClient  *http.Client
	timeout     time.Duration
}

// NewOpenAIEmbedder 创建OpenAI向量化器
func NewOpenAIEmbedder(config *conf.Conf) *OpenAIEmbedder {
	apiKey := config.Conf.GetString("embedding.api_key")
	if apiKey == "" {
		apiKey = config.Conf.GetString("llm.api_key") // 复用LLM的API Key
	}

	baseURL := config.Conf.GetString("embedding.base_url")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	model := config.Conf.GetString("embedding.model")
	if model == "" {
		model = "text-embedding-3-small"
	}

	dimensions := config.Conf.GetInt("embedding.dimensions")
	if dimensions == 0 {
		dimensions = 1536 // text-embedding-3-small默认维度
	}

	timeout := config.Conf.GetDuration("embedding.timeout")
	if timeout == 0 {
		timeout = 60 * time.Second
	}

	return &OpenAIEmbedder{
		apiKey:     apiKey,
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		model:      model,
		dimensions: dimensions,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// Embed 生成文本向量
func (e *OpenAIEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	req := EmbeddingRequest{
		Model: e.model,
		Input: texts,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", e.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+e.apiKey)

	resp, err := e.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openai embedding api error: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var embeddingResp EmbeddingResponse
	if err := json.Unmarshal(respBody, &embeddingResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// 按原始顺序返回向量
	result := make([][]float32, len(texts))
	for _, item := range embeddingResp.Data {
		if item.Index >= 0 && item.Index < len(result) {
			result[item.Index] = item.Embedding
		}
	}

	return result, nil
}

// EmbedOne 生成单条文本向量
func (e *OpenAIEmbedder) EmbedOne(ctx context.Context, text string) ([]float32, error) {
	vectors, err := e.Embed(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(vectors) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}
	return vectors[0], nil
}

// GetDimensions 获取向量维度
func (e *OpenAIEmbedder) GetDimensions() int {
	return e.dimensions
}

// GetModel 获取模型名称
func (e *OpenAIEmbedder) GetModel() string {
	return e.model
}

// SetDimensions 设置向量维度 (仅支持text-embedding-3)
func (e *OpenAIEmbedder) SetDimensions(dimensions int) {
	e.dimensions = dimensions
}

// EmbedBatch 批量嵌入文本 (实现pkg.embedding.Embedder接口)
func (e *OpenAIEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	return e.Embed(ctx, texts)
}

// Dimension 获取向量维度 (实现pkg.embedding.Embedder接口)
func (e *OpenAIEmbedder) Dimension() int {
	return e.dimensions
}
