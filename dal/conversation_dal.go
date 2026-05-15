package dal

import (
	"context"
	"fmt"
	"time"

	"ai-chat/ent"
	"ai-chat/ent/conversation"
)

type ConversationDAL struct {
	client *ent.Client
}

func NewConversationDAL(client *ent.Client) *ConversationDAL {
	return &ConversationDAL{client: client}
}

func (d *ConversationDAL) CreateConversation(ctx context.Context, title, userID, systemPrompt string, params map[string]interface{}, modelID string) (*ent.Conversation, error) {
	builder := d.client.Conversation.Create().
		SetTitle(title).
		SetUserID(userID).
		SetSystemPrompt(systemPrompt).
		SetMessageCount(0).
		SetInputTokens(0).
		SetOutputTokens(0).
		SetTotalCost(0)

	if params != nil {
		builder.SetParams(params)
	}
	if modelID != "" {
		builder.SetModelID(modelID)
	}

	conv, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create conversation: %w", err)
	}
	return conv, nil
}

func (d *ConversationDAL) GetConversationByID(ctx context.Context, id string) (*ent.Conversation, error) {
	conv, err := d.client.Conversation.Query().
		WithModel(func(q *ent.ModelQuery) {
			q.WithAPIKey()
		}).
		Where(conversation.IDEQ(id), conversation.DeletedAtIsNil()).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}
	return conv, nil
}

func (d *ConversationDAL) ListConversationsByUserID(ctx context.Context, userID string) ([]*ent.Conversation, error) {
	convs, err := d.client.Conversation.Query().
		WithModel().
		Where(conversation.UserID(userID), conversation.DeletedAtIsNil()).
		Order(ent.Desc(conversation.FieldUpdatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list conversations: %w", err)
	}
	return convs, nil
}

func (d *ConversationDAL) UpdateConversation(ctx context.Context, id, title, systemPrompt string, params map[string]interface{}) (*ent.Conversation, error) {
	builder := d.client.Conversation.UpdateOneID(id)

	if title != "" {
		builder.SetTitle(title)
	}
	if systemPrompt != "" {
		builder.SetSystemPrompt(systemPrompt)
	}
	if params != nil {
		builder.SetParams(params)
	}

	conv, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to update conversation: %w", err)
	}
	return conv, nil
}

func (d *ConversationDAL) CountConversations(ctx context.Context) (int, error) {
	return d.client.Conversation.Query().
		Where(conversation.DeletedAtIsNil()).
		Count(ctx)
}

func (d *ConversationDAL) GetRecentConversations(ctx context.Context, limit int) ([]*ent.Conversation, error) {
	convs, err := d.client.Conversation.Query().
		WithModel().
		Where(conversation.DeletedAtIsNil()).
		Order(ent.Desc(conversation.FieldUpdatedAt)).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent conversations: %w", err)
	}
	return convs, nil
}

func (d *ConversationDAL) UpdateConversationStats(ctx context.Context, id string, inputTokens, outputTokens int, totalCost float64) error {
	_, err := d.client.Conversation.UpdateOneID(id).
		AddInputTokens(inputTokens).
		AddOutputTokens(outputTokens).
		AddTotalCost(totalCost).
		AddMessageCount(1).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("failed to update conversation stats: %w", err)
	}
	return nil
}

func (d *ConversationDAL) DeleteConversation(ctx context.Context, id string) error {
	return d.client.Conversation.UpdateOneID(id).
		SetDeletedAt(time.Now()).
		Exec(ctx)
}
