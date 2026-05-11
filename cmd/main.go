package main

import (
	"log"

	"gin-demo/config"
	"gin-demo/internal/database"
	"gin-demo/router"
)

func main() {
	cfg := config.LoadConfig()

	_, err := database.InitWithDSN()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	log.Println("Database initialized successfully")

	r := router.SetupRouter(cfg)

	log.Printf("Server starting on %s", cfg.ServerAddress)
	if err := r.Run(cfg.ServerAddress); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
