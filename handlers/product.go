package handlers

import (
	"errors"

	"github.com/gin-gonic/gin"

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

func CreateProduct(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.CreateProduct(c.Request.Context(), req.Name, req.Description, req.Price, req.Stock)
	if err != nil {
		response.InternalErrorWithCode(c, code.ProductCreateFailed)
		return
	}

	response.Created(c, product, "Product created successfully")
}

func GetProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, code.MissingParameter)
		return
	}

	productDAL := dal.NewProductDAL(database.GetClient())
	product, err := productDAL.GetProductByID(c.Request.Context(), id)
	if err != nil {
		response.NotFoundWithCode(c, code.ProductNotFound)
		return
	}

	response.Success(c, product)
}

func ListProducts(c *gin.Context) {
	productDAL := dal.NewProductDAL(database.GetClient())
	products, err := productDAL.ListProducts(c.Request.Context())
	if err != nil {
		response.InternalErrorWithCode(c, code.ProductNotFound)
		return
	}

	response.Success(c, gin.H{
		"items": products,
		"total": len(products),
	})
}

func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, code.MissingParameter)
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
		if errors.Is(err, dal.ErrProductNotFound) {
			response.NotFoundWithCode(c, code.ProductNotFound)
			return
		}
		response.InternalErrorWithCode(c, code.ProductUpdateFailed)
		return
	}

	response.Created(c, product, "Product updated successfully")
}

func DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, code.MissingParameter)
		return
	}

	productDAL := dal.NewProductDAL(database.GetClient())
	if err := productDAL.DeleteProduct(c.Request.Context(), id); err != nil {
		if errors.Is(err, dal.ErrProductNotFound) {
			response.NotFoundWithCode(c, code.ProductNotFound)
			return
		}
		response.InternalErrorWithCode(c, code.ProductDeleteFailed)
		return
	}

	response.SuccessWithMessage(c, "Product deleted successfully")
}
