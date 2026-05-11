package config

import (
	"os"
)

type Config struct {
	ServerAddress string
	Mode          string
}

func LoadConfig() *Config {
	address := os.Getenv("SERVER_ADDRESS")
	if address == "" {
		address = ":8080"
	}

	mode := os.Getenv("GIN_MODE")
	if mode == "" {
		mode = "debug"
	}

	return &Config{
		ServerAddress: address,
		Mode:          mode,
	}
}
