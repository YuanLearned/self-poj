package router

import (
	"github.com/gin-gonic/gin"

	"gin-demo/config"
	"gin-demo/handlers"
	"gin-demo/services/codes"
	"gin-demo/services/product"
	"gin-demo/services/user"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	r.GET("/health", handlers.HealthCheck)

	api := r.Group("/api/v1")
	{
		api.GET("/hello", handlers.HelloWorld)
		api.GET("/codes", codes.GetAllCodes)
		api.GET("/codes/export", codes.ExportCodes)

		users := api.Group("/users")
		{
			users.POST("", user.CreateUser)
			users.GET("", user.ListUsers)
			users.GET("/:id", user.GetUser)
			users.PUT("/:id", user.UpdateUser)
			users.DELETE("/:id", user.DeleteUser)
		}

		products := api.Group("/products")
		{
			products.POST("", product.CreateProduct)
			products.GET("", product.ListProducts)
			products.GET("/:id", product.GetProduct)
			products.PUT("/:id", product.UpdateProduct)
			products.DELETE("/:id", product.DeleteProduct)
		}
	}

	return r
}
