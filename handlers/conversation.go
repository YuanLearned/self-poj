package handlers

import (
	"fmt"
	"github.com/gin-gonic/gin"

	"ai-chat/dal"
	"ai-chat/internal/database"
	"ai-chat/internal/response"
	"ai-chat/service"
)

type CreateConversationRequest struct {
	Title        string                 `json:"title" binding:"required"`
	UserID       string                 `json:"user_id" binding:"required"`
	SystemPrompt string                 `json:"system_prompt"`
	Params       map[string]interface{} `json:"params"`
	ModelID      string                 `json:"model_id"`
}

type UpdateConversationRequest struct {
	Title        string                 `json:"title"`
	SystemPrompt string                 `json:"system_prompt"`
	Params       map[string]interface{} `json:"params"`
}

type ChatRequest struct {
	Content string `json:"content" binding:"required"`
}

// CreateConversation godoc
// @Summary 创建对话
// @Description 创建新的对话会话
// @Tags conversations
// @Accept json
// @Produce json
// @Param conversation body CreateConversationRequest true "对话信息"
// @Success 201 {object} response.Response "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/conversations [post]
func CreateConversation(c *gin.Context) {
	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	conversationDAL := dal.NewConversationDAL(database.GetClient())
	conv, err := conversationDAL.CreateConversation(c.Request.Context(), req.Title, req.UserID, req.SystemPrompt, req.Params, req.ModelID)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Created(c, conv, "创建成功")
}

// GetConversation godoc
// @Summary 获取对话详情
// @Description 根据ID获取对话详情
// @Tags conversations
// @Accept json
// @Produce json
// @Param id path string true "对话ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/conversations/{id} [get]
func GetConversation(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	conversationDAL := dal.NewConversationDAL(database.GetClient())
	conv, err := conversationDAL.GetConversationByID(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, conv)
}

// ListConversations godoc
// @Summary 获取对话列表
// @Description 获取用户的所有对话
// @Tags conversations
// @Accept json
// @Produce json
// @Param user_id query string true "用户ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/conversations [get]
func ListConversations(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		response.BadRequest(c, nil)
		return
	}

	conversationDAL := dal.NewConversationDAL(database.GetClient())
	convs, err := conversationDAL.ListConversationsByUserID(c.Request.Context(), userID)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, gin.H{
		"items": convs,
		"total": len(convs),
	})
}

// UpdateConversation godoc
// @Summary 更新对话
// @Description 根据ID更新对话
// @Tags conversations
// @Accept json
// @Produce json
// @Param id path string true "对话ID"
// @Param conversation body UpdateConversationRequest true "更新信息"
// @Success 200 {object} response.Response "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/conversations/{id} [put]
func UpdateConversation(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	var req UpdateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	conversationDAL := dal.NewConversationDAL(database.GetClient())
	conv, err := conversationDAL.UpdateConversation(c.Request.Context(), id, req.Title, req.SystemPrompt, req.Params)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, conv)
}

// DeleteConversation godoc
// @Summary 删除对话
// @Description 根据ID删除对话
// @Tags conversations
// @Accept json
// @Produce json
// @Param id path string true "对话ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/conversations/{id} [delete]
func DeleteConversation(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	conversationDAL := dal.NewConversationDAL(database.GetClient())
	if err := conversationDAL.DeleteConversation(c.Request.Context(), id); err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除成功")
}

// GetConversationMessages godoc
// @Summary 获取对话消息
// @Description 获取对话的所有消息
// @Tags conversations
// @Accept json
// @Produce json
// @Param id path string true "对话ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/conversations/{id}/messages [get]
func GetConversationMessages(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	messageDAL := dal.NewMessageDAL(database.GetClient())
	msgs, err := messageDAL.GetMessagesByConversationID(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, gin.H{
		"items": msgs,
		"total": len(msgs),
	})
}

// Chat godoc
// @Summary 发送消息
// @Description 在对话中发送消息并获取回复
// @Tags conversations
// @Accept json
// @Produce json
// @Param id path string true "对话ID"
// @Param message body ChatRequest true "消息内容"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/conversations/{id}/chat [post]
func Chat(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	conversationDAL := dal.NewConversationDAL(database.GetClient())
	messageDAL := dal.NewMessageDAL(database.GetClient())

	conv, err := conversationDAL.GetConversationByID(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	if conv.Edges.Model == nil || conv.Edges.Model.Edges.APIKey == nil {
		response.BadRequest(c, fmt.Errorf("conversation model or API key not found"))
		return
	}

	userSeq, err := messageDAL.GetNextSequence(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	userMsg, err := messageDAL.CreateMessage(c.Request.Context(), "user", req.Content, "text", nil, userSeq, 0, 0, 0, id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	existingMsgs, err := messageDAL.GetMessagesByConversationID(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	var aiMessages []service.Message
	for _, m := range existingMsgs {
		aiMessages = append(aiMessages, service.Message{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	aiService := service.GetAIService()
	if aiService == nil {
		response.InternalServerError(c, fmt.Errorf("AI service not available"))
		return
	}
	aiParams := make(map[string]string)
	if conv.Params != nil {
		for k, v := range conv.Params {
			aiParams[k] = fmt.Sprintf("%v", v)
		}
	}
	aiResp, err := aiService.Chat(c.Request.Context(), conv.Edges.Model, conv.Edges.Model.Edges.APIKey, aiMessages, aiParams)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	assistantSeq, err := messageDAL.GetNextSequence(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	assistantContent := ""
	if len(aiResp.Choices) > 0 {
		assistantContent = aiResp.Choices[0].Message.Content
	}

	inputCost := float64(aiResp.Usage.PromptTokens) * conv.Edges.Model.PriceInput
	outputCost := float64(aiResp.Usage.CompletionTokens) * conv.Edges.Model.PriceOutput
	totalCost := inputCost + outputCost

	assistantMsg, err := messageDAL.CreateMessage(c.Request.Context(), "assistant", assistantContent, "text", nil, assistantSeq, aiResp.Usage.PromptTokens, aiResp.Usage.CompletionTokens, totalCost, id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	if err := conversationDAL.UpdateConversationStats(c.Request.Context(), id, aiResp.Usage.PromptTokens, aiResp.Usage.CompletionTokens, totalCost); err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, gin.H{
		"user_message":      userMsg,
		"assistant_message": assistantMsg,
	})
}
