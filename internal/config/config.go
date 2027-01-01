package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTP      HTTPConfig
	Log       LogConfig
	Database  DatabaseConfig
	RateLimit RateLimitConfig
	MCP       MCPConfig
}

type HTTPConfig struct {
	Addr string
}

type LogConfig struct {
	Level string
	// File 为本地日志文件路径，为空时不写文件。
	File string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RateLimitConfig struct {
	NominatimRPS   float64
	NominatimBurst int
}

// MCPConfig 配置 MCP 服务接入鉴权。
type MCPConfig struct {
	// Token 为访问 /mcp 所需的 Bearer Token。
	Token string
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
			File:  getString("LOG_FILE", "logs/oyasumi.log"),
		},
		Database: DatabaseConfig{
			Host:     getString("DB_HOST", ""),
			Port:     getString("DB_PORT", "5432"),
			User:     getString("DB_USER", ""),
			Password: getString("DB_PASSWORD", ""),
			Name:     getString("DB_NAME", "oyasumi"),
			SSLMode:  getString("DB_SSLMODE", "disable"),
		},
		RateLimit: RateLimitConfig{
			NominatimRPS:   getFloat("NOMINATIM_RPS", 5),
			NominatimBurst: getInt("NOMINATIM_BURST", 10),
		},
		MCP: MCPConfig{
			Token: getString("MCP_TOKEN", ""),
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
	if c.RateLimit.NominatimRPS <= 0 {
		return fmt.Errorf("NOMINATIM_RPS 必须大于 0")
	}
	if c.RateLimit.NominatimBurst < 1 {
		return fmt.Errorf("NOMINATIM_BURST 必须大于 0")
	}
	if strings.TrimSpace(c.MCP.Token) == "" {
		return fmt.Errorf("MCP_TOKEN 不能为空")
	}
	return nil
}

func getString(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getFloat(key string, fallback float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}

func getInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
