package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lengyue1084/gin-kit/internal/conf"
)

// ClaudeProvider Claude API提供者 (基于OpenAI兼容接口)
type ClaudeProvider struct {
	apiKey  string
	baseURL string
	model   string
	timeout time.Duration
}

// NewClaudeProvider 创建Claude提供者
func NewClaudeProvider(config *conf.Conf) *ClaudeProvider {
	apiKey := config.Conf.GetString("claude.api_key")
	baseURL := config.Conf.GetString("claude.base_url")
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}

	model := config.Conf.GetString("claude.model")
	if model == "" {
		model = "claude-sonnet-4-20250514"
	}

	timeout := config.Conf.GetDuration("claude.timeout")
	if timeout == 0 {
		timeout = 120 * time.Second
	}

	return &ClaudeProvider{
		apiKey:  apiKey,
		baseURL: strings.TrimSuffix(baseURL, "/"),
		model:   model,
		timeout: timeout,
	}
}

// Chat Claude对话 (使用Claude API格式)
func (p *ClaudeProvider) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	if req.MaxTokens == 0 {
		req.MaxTokens = 4096
	}

	// 转换请求格式为Claude格式
	claudeReq := &ClaudeRequest{
		Model:       p.model,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		Messages:    convertToClaudeMessages(req.Messages),
	}

	body, err := json.Marshal(claudeReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("anthropic-version", "2023-06-01")
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)

	client := &http.Client{Timeout: p.timeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	return p.parseClaudeResponse(resp)
}

// ChatStream Claude流式对话
func (p *ClaudeProvider) ChatStream(ctx context.Context, req *ChatRequest) (<-chan *ChatStreamResponse, error) {
	ch := make(chan *ChatStreamResponse)
	return ch, nil
}

// GetModel 获取当前模型
func (p *ClaudeProvider) GetModel() string {
	return p.model
}

// SetModel 设置模型
func (p *ClaudeProvider) SetModel(model string) {
	p.model = model
}

// ClaudeRequest Claude API请求
type ClaudeRequest struct {
	Model       string         `json:"model"`
	Messages    []ClaudeMessage `json:"messages"`
	MaxTokens   int            `json:"max_tokens"`
	Temperature float64        `json:"temperature,omitempty"`
	System      string         `json:"system,omitempty"`
	Stream      bool           `json:"stream,omitempty"`
}

// ClaudeMessage Claude消息
type ClaudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ClaudeResponse Claude API响应
type ClaudeResponse struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	Role         string         `json:"role"`
	Content      []ClaudeBlock  `json:"content"`
	Model        string         `json:"model"`
	StopReason   string         `json:"stop_reason"`
	StopSequence string        `json:"stop_sequence"`
	Usage        ClaudeUsage    `json:"usage"`
}

// ClaudeBlock Claude内容块
type ClaudeBlock struct {
	Type        string `json:"type"`
	Text        string `json:"text,omitempty"`
}

// ClaudeUsage Claude使用量
type ClaudeUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// convertToClaudeMessages 转换消息格式
func convertToClaudeMessages(messages []Message) []ClaudeMessage {
	var result []ClaudeMessage
	for _, msg := range messages {
		result = append(result, ClaudeMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}
	return result
}

// parseClaudeResponse 解析Claude响应
func (p *ClaudeProvider) parseClaudeResponse(resp *http.Response) (*ChatResponse, error) {
	var claudeResp ClaudeResponse
	if err := json.NewDecoder(resp.Body).Decode(&claudeResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// 提取文本内容
	var content strings.Builder
	for _, block := range claudeResp.Content {
		if block.Type == "text" {
			content.WriteString(block.Text)
		}
	}

	chatResp := &ChatResponse{
		ID:      claudeResp.ID,
		Object:  "chat.completion",
		Created: 0,
		Model:   claudeResp.Model,
		Choices: []Choice{
			{
				Index: 0,
				Message: Message{
					Role:    claudeResp.Role,
					Content: content.String(),
				},
				FinishReason: claudeResp.StopReason,
			},
		},
		Usage: Usage{
			PromptTokens:     claudeResp.Usage.InputTokens,
			CompletionTokens: claudeResp.Usage.OutputTokens,
			TotalTokens:      claudeResp.Usage.InputTokens + claudeResp.Usage.OutputTokens,
		},
	}

	return chatResp, nil
}
