package handlers

import (
	"gin-demo/dal"
	"gin-demo/internal/database"
	"gin-demo/internal/response"
	"github.com/gin-gonic/gin"
)

type RecentChatItem struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	ModelName string  `json:"model_name"`
	UpdatedAt string  `json:"updated_at"`
	Cost      float64 `json:"cost"`
}

type DashboardStatsResponse struct {
	Conversations int              `json:"conversations"`
	Models        int              `json:"models"`
	APIKeys       int              `json:"api_keys"`
	Users         int              `json:"users"`
	RecentChats   []RecentChatItem `json:"recent_chats"`
}

func GetDashboardStats(c *gin.Context) {
	ctx := c.Request.Context()
	client := database.GetClient()

	userDAL := dal.NewUserDAL(client)
	conversationDAL := dal.NewConversationDAL(client)
	modelDAL := dal.NewModelDAL(client)
	apikeyDAL := dal.NewAPIKeyDAL(client)

	convCount, err := conversationDAL.CountConversations(ctx)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	modelCount, err := modelDAL.CountModels(ctx)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	apikeyCount, err := apikeyDAL.CountAPIKeys(ctx)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	userCount, err := userDAL.CountUsers(ctx)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	recentConvs, err := conversationDAL.GetRecentConversations(ctx, 10)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	recentChats := make([]RecentChatItem, 0, len(recentConvs))
	for _, conv := range recentConvs {
		modelName := ""
		if conv.Edges.Model != nil {
			modelName = conv.Edges.Model.Name
		}
		recentChats = append(recentChats, RecentChatItem{
			ID:        conv.ID,
			Title:     conv.Title,
			ModelName: modelName,
			UpdatedAt: conv.UpdatedAt.Format("2006-01-02 15:04:05"),
			Cost:      conv.TotalCost,
		})
	}

	response.Success(c, DashboardStatsResponse{
		Conversations: convCount,
		Models:        modelCount,
		APIKeys:       apikeyCount,
		Users:         userCount,
		RecentChats:   recentChats,
	})
}
