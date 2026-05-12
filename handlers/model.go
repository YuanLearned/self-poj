package handlers

import (
	"github.com/gin-gonic/gin"

	"gin-demo/dal"
	"gin-demo/internal/database"
	"gin-demo/internal/response"
)

type CreateModelRequest struct {
	Name         string  `json:"name" binding:"required"`
	DisplayName  string  `json:"display_name" binding:"required"`
	Provider     string  `json:"provider" binding:"required"`
	ModelType    string  `json:"model_type" binding:"required"`
	PriceInput   float64 `json:"price_input"`
	PriceOutput  float64 `json:"price_output"`
	APIKeyID     string  `json:"api_key_id"`
}

type UpdateModelRequest struct {
	DisplayName string  `json:"display_name"`
	ModelType   string  `json:"model_type"`
	PriceInput  float64 `json:"price_input"`
	PriceOutput float64 `json:"price_output"`
	APIKeyID    string  `json:"api_key_id"`
}

// CreateModel godoc
// @Summary 创建模型
// @Description 创建新的AI模型配置
// @Tags models
// @Accept json
// @Produce json
// @Param model body CreateModelRequest true "模型信息"
// @Success 201 {object} response.Response "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/models [post]
func CreateModel(c *gin.Context) {
	var req CreateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	modelDAL := dal.NewModelDAL(database.GetClient())
	mdl, err := modelDAL.CreateModel(c.Request.Context(), req.Name, req.DisplayName, req.Provider, req.ModelType, req.PriceInput, req.PriceOutput, req.APIKeyID)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Created(c, mdl, "创建成功")
}

// GetModel godoc
// @Summary 获取模型详情
// @Description 根据ID获取模型详情
// @Tags models
// @Accept json
// @Produce json
// @Param id path string true "模型ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/models/{id} [get]
func GetModel(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	modelDAL := dal.NewModelDAL(database.GetClient())
	mdl, err := modelDAL.GetModelByID(c.Request.Context(), id)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, mdl)
}

// ListModels godoc
// @Summary 获取模型列表
// @Description 获取所有模型配置
// @Tags models
// @Accept json
// @Produce json
// @Param provider query string false "提供商筛选"
// @Success 200 {object} response.Response "成功"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/models [get]
func ListModels(c *gin.Context) {
	provider := c.Query("provider")
	modelDAL := dal.NewModelDAL(database.GetClient())

	var models []interface{}
	var err error

	if provider != "" {
		models, err = modelDAL.ListModelsByProvider(c.Request.Context(), provider)
	} else {
		models, err = modelDAL.ListModels(c.Request.Context())
	}

	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, gin.H{
		"items": models,
		"total": len(models),
	})
}

// UpdateModel godoc
// @Summary 更新模型
// @Description 根据ID更新模型配置
// @Tags models
// @Accept json
// @Produce json
// @Param id path string true "模型ID"
// @Param model body UpdateModelRequest true "更新信息"
// @Success 200 {object} response.Response "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/models/{id} [put]
func UpdateModel(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	var req UpdateModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	modelDAL := dal.NewModelDAL(database.GetClient())
	mdl, err := modelDAL.UpdateModel(c.Request.Context(), id, req.DisplayName, req.ModelType, req.PriceInput, req.PriceOutput, req.APIKeyID)
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, mdl)
}

// DeleteModel godoc
// @Summary 删除模型
// @Description 根据ID删除模型
// @Tags models
// @Accept json
// @Produce json
// @Param id path string true "模型ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/models/{id} [delete]
func DeleteModel(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, nil)
		return
	}

	modelDAL := dal.NewModelDAL(database.GetClient())
	if err := modelDAL.DeleteModel(c.Request.Context(), id); err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.SuccessWithMessage(c, "删除成功")
}
