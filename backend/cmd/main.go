package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"gin-demo/bootstrap"
	"gin-demo/router"
)

// @title Gin Demo API
// @version 1.0
// @description 这是一个基于Gin框架的示例API项目，包含用户管理、产品管理和日志查询功能
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
// @schemes http

func main() {
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	app := bootstrap.New()

	app.LoadConfig(*configPath)
	app.InitI18n()

	if err := app.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := app.InitLogger(); err != nil {
		log.Printf("Warning: Failed to initialize logger: %v", err)
	}
	defer app.CleanupLogger()

	if err := app.InitAIService(); err != nil {
		log.Printf("Warning: Failed to initialize AI service: %v", err)
	}

	r := router.SetupRouter(app.GetConfig())

	server := &http.Server{
		Addr:              app.GetConfig().Server.Address,
		Handler:           r,
		ReadTimeout:       time.Duration(app.GetConfig().Server.ReadTimeout) * time.Second,
		WriteTimeout:      time.Duration(app.GetConfig().Server.WriteTimeout) * time.Second,
		IdleTimeout:       time.Duration(app.GetConfig().Server.IdleTimeout) * time.Second,
		ReadHeaderTimeout: time.Duration(app.GetConfig().Server.ReadTimeout) * time.Second,
	}

	log.Printf("Server starting on %s with timeout: read=%ds, write=%ds, idle=%ds",
		app.GetConfig().Server.Address,
		app.GetConfig().Server.ReadTimeout,
		app.GetConfig().Server.WriteTimeout,
		app.GetConfig().Server.IdleTimeout)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Failed to start server: %v", err)
	}
}
