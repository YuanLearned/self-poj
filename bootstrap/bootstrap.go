package bootstrap

import (
	"log"

	"gin-demo/config"
	"gin-demo/internal/database"
	"gin-demo/internal/i18n"
	"gin-demo/internal/logger"
	"gin-demo/service"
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
	db, err := database.InitWithConfig(b.config)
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

func (b *Bootstrap) InitLogger() error {
	if !b.config.Log.Enabled {
		log.Println("Logger is disabled")
		return nil
	}

	chClient, err := logger.NewClickHouseClient(
		b.config.Log.ClickHouse,
		b.config.Log.AsyncBufferSize,
	)
	if err != nil {
		return err
	}

	svc, err := logger.NewLogService(chClient, b.config.Log.AsyncBufferSize)
	if err != nil {
		return err
	}

	svc.Start()
	b.cleanup = append(b.cleanup, func() {
		svc.Stop()
		chClient.Stop()
	})

	log.Println("Logger initialized successfully")
	return nil
}

func (b *Bootstrap) InitAIService() error {
	grpcAddr := b.config.GRPC.Address
	if grpcAddr == "" {
		grpcAddr = "localhost:50051"
	}
	if err := service.InitGlobalAIService(grpcAddr); err != nil {
		log.Printf("Warning: Failed to connect AI service at %s: %v", grpcAddr, err)
		return nil
	}
	log.Printf("AI service connected at %s", grpcAddr)
	b.cleanup = append(b.cleanup, func() {
		service.CloseGlobalAIService()
	})
	return nil
}

func (b *Bootstrap) CleanupLogger() {
	for _, fn := range b.cleanup {
		fn()
	}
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
