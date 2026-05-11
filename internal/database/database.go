package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"gin-demo/ent"
)

type Database struct {
	Client *ent.Client
}

var DB *Database

func Init(dsn string) (*Database, error) {
	client, err := ent.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := client.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if err := client.AutoMigrate(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database connected and migrated successfully")

	DB = &Database{Client: client}
	return DB, nil
}

func InitWithDSN() (*Database, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "./gin-demo.db"
	}
	return Init(dsn)
}

func Close() error {
	if DB != nil && DB.Client != nil {
		return DB.Client.Close()
	}
	return nil
}

func GetClient() *ent.Client {
	if DB == nil {
		return nil
	}
	return DB.Client
}
