package services

import (
	"github.com/gin-gonic/gin"

	"gin-demo/services/codes"
	"gin-demo/services/product"
	"gin-demo/services/user"
)

type Service struct {
	Name   string
	Routes func(*gin.RouterGroup)
}

func RegisterServices(api *gin.RouterGroup) {
	servicesList := []Service{
		{
			Name: "user",
			Routes: func(group *gin.RouterGroup) {
				users := group.Group("/users")
				{
					users.POST("", user.CreateUser)
					users.GET("", user.ListUsers)
					users.GET("/:id", user.GetUser)
					users.PUT("/:id", user.UpdateUser)
					users.DELETE("/:id", user.DeleteUser)
				}
			},
		},
		{
			Name: "product",
			Routes: func(group *gin.RouterGroup) {
				products := group.Group("/products")
				{
					products.POST("", product.CreateProduct)
					products.GET("", product.ListProducts)
					products.GET("/:id", product.GetProduct)
					products.PUT("/:id", product.UpdateProduct)
					products.DELETE("/:id", product.DeleteProduct)
				}
			},
		},
		{
			Name: "codes",
			Routes: func(group *gin.RouterGroup) {
				group.GET("/codes", codes.GetAllCodes)
				group.GET("/codes/export", codes.ExportCodes)
			},
		},
	}

	for _, service := range servicesList {
		service.Routes(api)
	}
}
