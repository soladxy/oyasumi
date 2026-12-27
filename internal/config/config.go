package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTP     HTTPConfig
	Log      LogConfig
	Database DatabaseConfig
}

type HTTPConfig struct {
	Addr string
}

type LogConfig struct {
	Level string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func Load() (*Config, error) {
	// 本地开发读取 .env；文件不存在或容器内直接使用进程环境变量。
	_ = godotenv.Load()

	cfg := &Config{
		HTTP: HTTPConfig{
			Addr: getString("HTTP_ADDR", ":18848"),
		},
		Log: LogConfig{
			Level: strings.ToLower(getString("LOG_LEVEL", "info")),
		},
		Database: DatabaseConfig{
			Host:     getString("DB_HOST", ""),
			Port:     getString("DB_PORT", "5432"),
			User:     getString("DB_USER", ""),
			Password: getString("DB_PASSWORD", ""),
			Name:     getString("DB_NAME", "oyasumi"),
			SSLMode:  getString("DB_SSLMODE", "disable"),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.HTTP.Addr) == "" {
		return fmt.Errorf("HTTP_ADDR 不能为空")
	}
	if c.Database.Host == "" {
		return fmt.Errorf("DB_HOST 不能为空")
	}
	if c.Database.Port == "" {
		return fmt.Errorf("DB_PORT 不能为空")
	}
	if c.Database.User == "" {
		return fmt.Errorf("DB_USER 不能为空")
	}
	if c.Database.Name == "" {
		return fmt.Errorf("DB_NAME 不能为空")
	}
	return nil
}

func getString(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
