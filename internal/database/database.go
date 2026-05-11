package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"gin-demo/ent"
	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	Client *ent.Client
}

var DB *Database

func Init(dsn string) (*Database, error) {
	// 在 DSN 中添加 _fk=1 启用外键支持
	dsnWithFK := dsn
	if dsn != "" && dsn != ":memory:" {
		dsnWithFK = dsn + "?_fk=1"
	} else {
		dsnWithFK = ":memory:?_fk=1"
	}
	client, err := ent.Open("sqlite3", dsnWithFK)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Run migrations
	if err := client.Schema.Create(context.Background()); err != nil {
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
