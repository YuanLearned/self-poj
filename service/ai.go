package service

import (
	"context"
	"fmt"

	"ai-chat/ent"
)

type Message struct {
	Role    string
	Content string
}

type ChatResponse struct {
	ID      string
	Object  string
	Created int64
	Model   string
	Choices []Choice
	Usage   Usage
}

type Choice struct {
	Index        int
	Message      Message
	FinishReason string
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

var globalAIService *AIService

type AIService struct {
	grpcClient *GrpcAIClient
}

func NewAIService(grpcAddr string) (*AIService, error) {
	grpcClient, err := NewGrpcAIClient(grpcAddr)
	if err != nil {
		return nil, err
	}

	return &AIService{
		grpcClient: grpcClient,
	}, nil
}

func InitGlobalAIService(grpcAddr string) error {
	svc, err := NewAIService(grpcAddr)
	if err != nil {
		return fmt.Errorf("failed to init global AI service: %w", err)
	}
	globalAIService = svc
	return nil
}

func GetAIService() *AIService {
	return globalAIService
}

func (s *AIService) Chat(ctx context.Context, model *ent.Model, apiKey *ent.APIKey, messages []Message, params map[string]string) (*ChatResponse, error) {
	if s.grpcClient == nil {
		return nil, fmt.Errorf("AI service not connected")
	}

	return s.grpcClient.Chat(ctx, model.Name, model.Provider, apiKey.APIKey, apiKey.BaseURL, messages, params)
}

func (s *AIService) Close() error {
	if s.grpcClient != nil {
		return s.grpcClient.Close()
	}
	return nil
}

func CloseGlobalAIService() {
	if globalAIService != nil {
		_ = globalAIService.Close()
	}
}
