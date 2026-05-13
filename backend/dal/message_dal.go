package dal

import (
	"context"
	"fmt"

	"gin-demo/ent"
	"gin-demo/ent/conversation"
	"gin-demo/ent/message"
)

type MessageDAL struct {
	client *ent.Client
}

func NewMessageDAL(client *ent.Client) *MessageDAL {
	return &MessageDAL{client: client}
}

func (d *MessageDAL) CreateMessage(ctx context.Context, role, content, contentType string, meta map[string]interface{}, sequence int, inputTokens, outputTokens int, cost float64, conversationID string) (*ent.Message, error) {
	builder := d.client.Message.Create().
		SetRole(role).
		SetContent(content).
		SetContentType(contentType).
		SetSequence(sequence).
		SetInputTokens(inputTokens).
		SetOutputTokens(outputTokens).
		SetCost(cost).
		SetConversationID(conversationID)

	if meta != nil {
		builder.SetMeta(meta)
	}

	msg, err := builder.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}
	return msg, nil
}

func (d *MessageDAL) GetMessagesByConversationID(ctx context.Context, conversationID string) ([]*ent.Message, error) {
	msgs, err := d.client.Message.Query().
		Where(message.HasConversationWith(conversation.IDEQ(conversationID))).
		Order(ent.Asc(message.FieldSequence)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get messages: %w", err)
	}
	return msgs, nil
}

func (d *MessageDAL) GetNextSequence(ctx context.Context, conversationID string) (int, error) {
	count, err := d.client.Message.Query().
		Where(message.HasConversationWith(conversation.IDEQ(conversationID))).
		Count(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get next sequence: %w", err)
	}
	return count + 1, nil
}

func (d *MessageDAL) DeleteMessage(ctx context.Context, id string) error {
	if err := d.client.Message.DeleteOneID(id).Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}
	return nil
}
