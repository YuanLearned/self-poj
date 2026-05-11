package main

import (
	"flag"
	"log"

	"gin-demo/config"
	"gin-demo/internal/database"
	"gin-demo/internal/i18n"
	"gin-demo/router"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	i18n.Setup()

	_, err = database.InitWithDSN()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	log.Println("Database initialized successfully")

	r := router.SetupRouter(cfg)

	log.Printf("Server starting on %s", cfg.Server.Address)
	if err := r.Run(cfg.Server.Address); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
