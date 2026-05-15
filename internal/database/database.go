package database

import (
	"context"
	"fmt"
	"log"
	"strings"

	"gin-demo/config"
	"gin-demo/ent"
	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	Client *ent.Client
}

var DB *Database

func Init(dsn string) (*Database, error) {
	// 确保 DSN 包含 _fk=1 启用外键支持
	dsnWithFK := dsn
	if dsn == "" || dsn == ":memory:" {
		dsnWithFK = ":memory:?_fk=1"
	} else if !strings.Contains(dsn, "_fk=") {
		if strings.Contains(dsn, "?") {
			dsnWithFK = dsn + "&_fk=1"
		} else {
			dsnWithFK = dsn + "?_fk=1"
		}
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

func InitWithConfig(cfg *config.Config) (*Database, error) {
	return Init(cfg.Database.DSN)
}

func InitWithDSN() (*Database, error) {
	cfg := config.GetConfig()
	if cfg != nil {
		return InitWithConfig(cfg)
	}
	// 降级为默认
	return Init("file:ent?mode=memory&cache=shared&_fk=1")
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
