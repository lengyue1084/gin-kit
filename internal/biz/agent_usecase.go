package biz

import (
	"context"

	"github.com/lengyue1084/gin-kit/internal/data"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/llm"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

// AgentUseCase Agent用例
type AgentUseCase struct {
	botRepo          data.BotRepo
	conversationRepo data.ConversationRepo
	messageRepo      data.MessageRepo
	llmProvider      *llm.OpenAIProvider
	log              *logger.Logger
}

// NewAgentUseCase 创建Agent用例
func NewAgentUseCase(
	botRepo data.BotRepo,
	conversationRepo data.ConversationRepo,
	messageRepo data.MessageRepo,
	llmProvider *llm.OpenAIProvider,
	log *logger.Logger,
) *AgentUseCase {
	return &AgentUseCase{
		botRepo:          botRepo,
		conversationRepo: conversationRepo,
		messageRepo:      messageRepo,
		llmProvider:      llmProvider,
		log:              log,
	}
}

// CreateBot 创建机器人
func (uc *AgentUseCase) CreateBot(ctx context.Context, bot *model.Bot) error {
	return uc.botRepo.Create(ctx, bot)
}

// UpdateBot 更新机器人
func (uc *AgentUseCase) UpdateBot(ctx context.Context, bot *model.Bot) error {
	return uc.botRepo.Update(ctx, bot)
}

// DeleteBot 删除机器人
func (uc *AgentUseCase) DeleteBot(ctx context.Context, id int64) error {
	return uc.botRepo.Delete(ctx, id)
}

// GetBot 获取机器人详情
func (uc *AgentUseCase) GetBot(ctx context.Context, id int64) (*model.Bot, error) {
	return uc.botRepo.GetByID(ctx, id)
}

// ListBots 列出机器人
func (uc *AgentUseCase) ListBots(ctx context.Context, query *data.BotQuery) ([]*model.Bot, int64, error) {
	return uc.botRepo.List(ctx, query)
}

// PublishBot 发布机器人
func (uc *AgentUseCase) PublishBot(ctx context.Context, id int64) error {
	bot, err := uc.botRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	bot.Status = model.BotStatusPublished
	return uc.botRepo.Update(ctx, bot)
}

// CreateConversation 创建对话
func (uc *AgentUseCase) CreateConversation(ctx context.Context, conv *model.Conversation) error {
	return uc.conversationRepo.Create(ctx, conv)
}

// ListConversations 列出对话
func (uc *AgentUseCase) ListConversations(ctx context.Context, query *data.ConversationQuery) ([]*model.Conversation, int64, error) {
	return uc.conversationRepo.List(ctx, query)
}

// GetConversation 获取对话详情
func (uc *AgentUseCase) GetConversation(ctx context.Context, id int64) (*model.Conversation, error) {
	return uc.conversationRepo.GetByID(ctx, id)
}

// Chat 对话
func (uc *AgentUseCase) Chat(ctx context.Context, convID int64, userMsg string) (*model.Message, error) {
	// 获取对话
	conv, err := uc.conversationRepo.GetByID(ctx, convID)
	if err != nil {
		return nil, err
	}

	// 获取机器人
	bot, err := uc.botRepo.GetByID(ctx, conv.BotID)
	if err != nil {
		return nil, err
	}

	// 获取历史消息
	messages, _ := uc.messageRepo.GetMessages(ctx, convID)

	// 构建消息列表
	msgs := make([]llm.Message, 0, len(messages)+2)
	if bot.Prompt != "" {
		msgs = append(msgs, llm.Message{Role: "system", Content: bot.Prompt})
	}
	for _, m := range messages {
		msgs = append(msgs, llm.Message{Role: m.Role, Content: m.Content})
	}
	msgs = append(msgs, llm.Message{Role: model.MessageRoleUser, Content: userMsg})

	// 调用LLM
	modelName := bot.Model
	if modelName == "" {
		modelName = "gpt-4o-mini"
	}

	resp, err := uc.llmProvider.Chat(ctx, &llm.ChatRequest{
		Model:    modelName,
		Messages: msgs,
	})
	if err != nil {
		return nil, err
	}

	// 保存用户消息
	userMessage := &model.Message{
		ConversationID: convID,
		Role:          model.MessageRoleUser,
		Content:       userMsg,
		Tokens:        resp.Usage.TotalTokens,
	}
	uc.messageRepo.SaveMessage(ctx, userMessage)

	// 保存助手回复
	assistantMessage := &model.Message{
		ConversationID: convID,
		Role:          model.MessageRoleAssistant,
		Content:       resp.Choices[0].Message.Content,
		Model:         resp.Model,
		Tokens:        resp.Usage.TotalTokens,
	}
	uc.messageRepo.SaveMessage(ctx, assistantMessage)

	return assistantMessage, nil
}
