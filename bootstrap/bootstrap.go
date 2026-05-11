package bootstrap

import (
	"gin-demo/config"
	"gin-demo/internal/database"
	"gin-demo/internal/i18n"
)

type Config = config.Config

type Bootstrap struct {
	config  *config.Config
	db      *database.Database
	cleanup []func()
}

func New() *Bootstrap {
	return &Bootstrap{
		cleanup: make([]func(), 0),
	}
}

func (b *Bootstrap) LoadConfig(configPath string) *Bootstrap {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		panic(err)
	}
	b.config = cfg
	return b
}

func (b *Bootstrap) InitDatabase() error {
	db, err := database.InitWithDSN()
	if err != nil {
		return err
	}

	b.db = db
	b.cleanup = append(b.cleanup, func() {
		database.Close()
	})

	return nil
}

func (b *Bootstrap) InitI18n() *Bootstrap {
	i18n.Setup()
	return b
}

func (b *Bootstrap) GetConfig() *config.Config {
	return b.config
}

func (b *Bootstrap) GetDatabase() *database.Database {
	return b.db
}

func (b *Bootstrap) Cleanup() {
	for _, fn := range b.cleanup {
		fn()
	}
}
