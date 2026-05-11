package main

import (
	"flag"
	"log"

	"gin-demo/bootstrap"
	"gin-demo/router"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	app := bootstrap.New()

	app.LoadConfig(*configPath)
	app.InitI18n()

	if err := app.InitDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer app.Cleanup()

	r := router.SetupRouter(app.GetConfig())

	log.Printf("Server starting on %s", app.GetConfig().Server.Address)
	if err := r.Run(app.GetConfig().Server.Address); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
