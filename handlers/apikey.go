package handlers

import (
	"github.com/gin-gonic/gin"

	apperrors "gin-demo/internal/errors"
	"gin-demo/dal"
	"gin-demo/internal/database"
	"gin-demo/internal/response"
)

type CreateAPIKeyRequest struct {
	Name     string                 `json:"name" binding:"required"`
	Provider string                 `json:"provider" binding:"required"`
	APIKey   string                 `json:"api_key" binding:"required"`
	BaseURL  string                 `json:"base_url"`
	Enabled  bool                   `json:"enabled"`
	Config   map[string]interface{} `json:"config"`
}

type UpdateAPIKeyRequest struct {
	Name     string                 `json:"name"`
	APIKey   string                 `json:"api_key"`
	BaseURL  string                 `json:"base_url"`
	Enabled  *bool                  `json:"enabled"`
	Config   map[string]interface{} `json:"config"`
}

// CreateAPIKey godoc
// @Summary 创建API密钥
// @Description 创建新的API密钥配置
// @Tags apikeys
// @Accept json
// @Produce json
// @Param apikey body CreateAPIKeyRequest true "API密钥信息"
// @Success 201 {object} response.Response "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/apikeys [post]
func CreateAPIKey(c *gin.Context) {
	var req CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	apiKeyDAL := dal.NewAPIKeyDAL(database.GetClient())
	key, err := apiKeyDAL.CreateAPIKey(c.Request.Context(), req.Name, req.Provider, req.APIKey, req.BaseURL, req.Enabled, req.Config)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Created(c, key, "创建成功")
}

// GetAPIKey godoc
// @Summary 获取API密钥详情
// @Description 根据ID获取API密钥详情
// @Tags apikeys
// @Accept json
// @Produce json
// @Param id path string true "API密钥ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/apikeys/{id} [get]
func GetAPIKey(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	apiKeyDAL := dal.NewAPIKeyDAL(database.GetClient())
	key, err := apiKeyDAL.GetAPIKeyByID(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, key)
}

// ListAPIKeys godoc
// @Summary 获取API密钥列表
// @Description 获取所有API密钥配置
// @Tags apikeys
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "成功"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/apikeys [get]
func ListAPIKeys(c *gin.Context) {
	apiKeyDAL := dal.NewAPIKeyDAL(database.GetClient())
	keys, err := apiKeyDAL.ListAPIKeys(c.Request.Context())
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, gin.H{
		"items": keys,
		"total": len(keys),
	})
}

// UpdateAPIKey godoc
// @Summary 更新API密钥
// @Description 根据ID更新API密钥配置
// @Tags apikeys
// @Accept json
// @Produce json
// @Param id path string true "API密钥ID"
// @Param apikey body UpdateAPIKeyRequest true "更新信息"
// @Success 200 {object} response.Response "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/apikeys/{id} [put]
func UpdateAPIKey(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	var req UpdateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	apiKeyDAL := dal.NewAPIKeyDAL(database.GetClient())
	key, err := apiKeyDAL.GetAPIKeyByID(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	enabled := key.Enabled
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	updatedKey, err := apiKeyDAL.UpdateAPIKey(c.Request.Context(), id, req.Name, req.APIKey, req.BaseURL, enabled, req.Config)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, updatedKey)
}

// DeleteAPIKey godoc
// @Summary 删除API密钥
// @Description 根据ID删除API密钥
// @Tags apikeys
// @Accept json
// @Produce json
// @Param id path string true "API密钥ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/apikeys/{id} [delete]
func DeleteAPIKey(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	apiKeyDAL := dal.NewAPIKeyDAL(database.GetClient())
	if err := apiKeyDAL.DeleteAPIKey(c.Request.Context(), id); err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除成功")
}
