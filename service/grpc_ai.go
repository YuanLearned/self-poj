package service

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "ai-chat/proto/pb"
)

type GrpcAIClient struct {
	conn   *grpc.ClientConn
	client pb.AIServiceClient
}

func NewGrpcAIClient(addr string) (*GrpcAIClient, error) {
	conn, err := grpc.Dial(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create AI service client: %w", err)
	}

	return &GrpcAIClient{
		conn:   conn,
		client: pb.NewAIServiceClient(conn),
	}, nil
}

func (c *GrpcAIClient) Chat(ctx context.Context, model, provider, apiKey, baseURL string, messages []Message, params map[string]string) (*ChatResponse, error) {
	pbMessages := make([]*pb.Message, len(messages))
	for i, msg := range messages {
		pbMessages[i] = &pb.Message{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	req := &pb.ChatRequest{
		Model:      model,
		Provider:   provider,
		ApiKey:     apiKey,
		BaseUrl:    baseURL,
		Messages:   pbMessages,
		Parameters: params,
	}

	resp, err := c.client.Chat(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to call AI service: %w", err)
	}

	result := &ChatResponse{
		ID:      resp.Id,
		Object:  resp.Object,
		Created: resp.Created,
		Model:   resp.Model,
		Usage: Usage{
			PromptTokens:     int(resp.Usage.PromptTokens),
			CompletionTokens: int(resp.Usage.CompletionTokens),
			TotalTokens:      int(resp.Usage.TotalTokens),
		},
	}

	for _, choice := range resp.Choices {
		result.Choices = append(result.Choices, Choice{
			Index: int(choice.Index),
			Message: Message{
				Role:    choice.Message.Role,
				Content: choice.Message.Content,
			},
			FinishReason: choice.FinishReason,
		})
	}

	return result, nil
}

func (c *GrpcAIClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
