package handlers

import (
	"github.com/gin-gonic/gin"

	apperrors "gin-demo/internal/errors"
	"gin-demo/dal"
	"gin-demo/internal/code"
	"gin-demo/internal/database"
	"gin-demo/internal/response"
)

type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock"`
}

type UpdateProductRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// CreateProduct godoc
// @Summary 创建新产品
// @Description 创建一个新的产品
// @Tags products
// @Accept json
// @Produce json
// @Param product body CreateProductRequest true "产品信息"
// @Success 201 {object} response.Response "创建成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/products [post]
func CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.CreateProduct(c.Request.Context(), req.Name, req.Description, req.Price, req.Stock)
	if err != nil {
		appErr := apperrors.WrapProductCreateError(err, req.Name)
		response.InternalServerError(c, appErr)
		return
	}

	response.Created(c, product, "创建成功")
}

// GetProduct godoc
// @Summary 获取产品详情
// @Description 根据产品ID获取产品详细信息
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "产品ID"
// @Success 200 {object} response.Response "成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/products/{id} [get]
func GetProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		appErr := apperrors.FromCode(code.InvalidParamCode).
			WithField("parameter", "id").
			WithStack()
		response.AppError(c, appErr)
		return
	}

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.GetProductByID(c.Request.Context(), id)
	if err != nil {
		appErr := apperrors.WrapProductQueryError(err, id)
		response.AppError(c, appErr)
		return
	}

	response.Success(c, product)
}

// ListProducts godoc
// @Summary 获取产品列表
// @Description 获取所有产品的列表
// @Tags products
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "成功"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/products [get]
func ListProducts(c *gin.Context) {
	productDAL := dal.NewProductDAL(database.GetClient())
	products, err := productDAL.ListProducts(c.Request.Context())
	if err != nil {
		appErr := apperrors.FromCode(code.ProductCreateFailedCode).
			WithStack()
		response.InternalServerError(c, appErr)
		return
	}

	response.Success(c, gin.H{
		"items": products,
		"total": len(products),
	})
}

// UpdateProduct godoc
// @Summary 更新产品信息
// @Description 根据产品ID更新产品信息
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "产品ID"
// @Param product body UpdateProductRequest true "产品信息"
// @Success 201 {object} response.Response "更新成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/products/{id} [put]
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		appErr := apperrors.FromCode(code.InvalidParamCode).
			WithField("parameter", "id").
			WithStack()
		response.AppError(c, appErr)
		return
	}

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.UpdateProduct(c.Request.Context(), id, req.Name, req.Price, req.Stock)
	if err != nil {
		appErr := apperrors.WrapProductUpdateError(err, id)
		response.AppError(c, appErr)
		return
	}

	response.Created(c, product, "更新成功")
}

// DeleteProduct godoc
// @Summary 删除产品
// @Description 根据产品ID删除产品
// @Tags products
// @Accept json
// @Produce json
// @Param id path string true "产品ID"
// @Success 200 {object} response.Response "删除成功"
// @Failure 400 {object} response.Response "请求参数错误"
// @Failure 500 {object} response.Response "服务器内部错误"
// @Router /api/v1/products/{id} [delete]
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		appErr := apperrors.FromCode(code.InvalidParamCode).
			WithField("parameter", "id").
			WithStack()
		response.AppError(c, appErr)
		return
	}

	productDAL := dal.NewProductDAL(database.GetClient())
	if err := productDAL.DeleteProduct(c.Request.Context(), id); err != nil {
		appErr := apperrors.WrapProductDeleteError(err, id)
		response.AppError(c, appErr)
		return
	}

	response.SuccessWithMessage(c, "删除成功")
}
