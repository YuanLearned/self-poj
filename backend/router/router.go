package router

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "gin-demo/docs"

	"gin-demo/config"
	"gin-demo/handlers"
	"gin-demo/middleware"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())

	if cfg.Log.Enabled {
		r.Use(middleware.RequestLogger())
	}

	r.GET("/health", handlers.HealthCheck)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		api.GET("/dashboard/stats", handlers.GetDashboardStats)
		api.GET("/hello", handlers.HelloWorld)
		api.GET("/codes", handlers.GetAllCodes)
		api.GET("/codes/export", handlers.ExportCodes)

		users := api.Group("/users")
		{
			users.POST("", handlers.CreateUser)
			users.GET("", handlers.ListUsers)
			users.GET("/:id", handlers.GetUser)
			users.PUT("/:id", handlers.UpdateUser)
			users.DELETE("/:id", handlers.DeleteUser)
		}

		products := api.Group("/products")
		{
			products.POST("", handlers.CreateProduct)
			products.GET("", handlers.ListProducts)
			products.GET("/:id", handlers.GetProduct)
			products.PUT("/:id", handlers.UpdateProduct)
			products.DELETE("/:id", handlers.DeleteProduct)
		}

		logs := api.Group("/logs")
		{
			logs.GET("", handlers.GetLogs)
			logs.GET("/request/:request_id", handlers.GetLogByRequestID)
			logs.GET("/trace/:trace_id", handlers.GetLogByTraceID)
			logs.GET("/errors", handlers.GetErrorLogs)
		}

		apikeys := api.Group("/apikeys")
		{
			apikeys.POST("", handlers.CreateAPIKey)
			apikeys.GET("", handlers.ListAPIKeys)
			apikeys.GET("/:id", handlers.GetAPIKey)
			apikeys.PUT("/:id", handlers.UpdateAPIKey)
			apikeys.DELETE("/:id", handlers.DeleteAPIKey)
		}

		models := api.Group("/models")
		{
			models.POST("", handlers.CreateModel)
			models.GET("", handlers.ListModels)
			models.GET("/:id", handlers.GetModel)
			models.PUT("/:id", handlers.UpdateModel)
			models.DELETE("/:id", handlers.DeleteModel)
		}

		conversations := api.Group("/conversations")
		{
			conversations.POST("", handlers.CreateConversation)
			conversations.GET("", handlers.ListConversations)
			conversations.GET("/:id", handlers.GetConversation)
			conversations.PUT("/:id", handlers.UpdateConversation)
			conversations.DELETE("/:id", handlers.DeleteConversation)
			conversations.GET("/:id/messages", handlers.GetConversationMessages)
			conversations.POST("/:id/chat", handlers.Chat)
		}
	}

	return r
}
