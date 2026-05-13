package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Log      LogConfig      `mapstructure:"log"`
	GRPC     GRPCConfig     `mapstructure:"grpc"`
}

type GRPCConfig struct {
	Address string `mapstructure:"address"`
}

type ServerConfig struct {
	Address      string `mapstructure:"address"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
	IdleTimeout  int    `mapstructure:"idle_timeout"`
}

type DatabaseConfig struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`
}

type LogConfig struct {
	Enabled         bool              `mapstructure:"enabled"`
	Level           string            `mapstructure:"level"`
	ServiceName     string            `mapstructure:"service_name"`
	Environment     string            `mapstructure:"environment"`
	FilteredPaths   []string          `mapstructure:"filtered_paths"`
	FilteredPrefix  []string          `mapstructure:"filtered_prefix"`
	AsyncBufferSize int               `mapstructure:"async_buffer_size"`
	ClickHouse      ClickHouseConfig  `mapstructure:"clickhouse"`
}

type ClickHouseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	Debug    bool   `mapstructure:"debug"`
}

var globalConfig *Config
var GlobalLogConfig = &LogConfig{
	Enabled:         true,
	Level:         "info",
	ServiceName:  "gin-app",
	Environment:  "development",
	AsyncBufferSize: 1000,
}

func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()

	v.SetConfigName("config")
	v.SetConfigType("yaml")

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
	}

	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil, fmt.Errorf("config file not found: %w", err)
		}
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config into struct: %w", err)
	}

	globalConfig = &cfg
	GlobalLogConfig = &cfg.Log
	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.address", ":8080")
	v.SetDefault("server.mode", "debug")
	v.SetDefault("server.read_timeout", 30)
	v.SetDefault("server.write_timeout", 30)
	v.SetDefault("server.idle_timeout", 60)
	v.SetDefault("database.driver", "sqlite3")
	v.SetDefault("database.dsn", "file:ent?mode=memory&cache=shared&_fk=1")
	v.SetDefault("log.enabled", true)
	v.SetDefault("log.level", "info")
	v.SetDefault("log.service_name", "gin-app")
	v.SetDefault("log.environment", "development")
	v.SetDefault("log.filtered_paths", []string{})
	v.SetDefault("log.filtered_prefix", []string{"/api/v1/codes"})
	v.SetDefault("log.async_buffer_size", 1000)
	v.SetDefault("log.clickhouse.host", "localhost")
	v.SetDefault("log.clickhouse.port", 9000)
	v.SetDefault("log.clickhouse.user", "admin")
	v.SetDefault("log.clickhouse.password", "admin123")
	v.SetDefault("log.clickhouse.database", "gin_logs")
	v.SetDefault("log.clickhouse.debug", false)
	v.SetDefault("grpc.address", "localhost:50051")
}

func GetConfig() *Config {
	return globalConfig
}
