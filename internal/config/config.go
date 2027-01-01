package config

import (
	"fmt"
	"strings"

	"github.com/BoRuDar/configuration/v5"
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
	Addr string `env:"HTTP_ADDR" default:":18848"`
}

type LogConfig struct {
	Level string `env:"LOG_LEVEL" default:"info"`
	// File 为本地日志文件路径，为空时不写文件。
	File string `env:"LOG_FILE" default:"logs/oyasumi.log"`
}

type DatabaseConfig struct {
	Host string `env:"DB_HOST"`
	Port string `env:"DB_PORT" default:"5432"`
	User string `env:"DB_USER"`
	// v5 要求每个字段都被某个 provider 成功赋值；密码允许为空，用空格占位后在 normalize 中清空。
	Password string `env:"DB_PASSWORD" default:" "`
	Name     string `env:"DB_NAME" default:"oyasumi"`
	SSLMode  string `env:"DB_SSLMODE" default:"disable"`
}

type RateLimitConfig struct {
	NominatimRPS   float64 `env:"NOMINATIM_RPS" default:"5"`
	NominatimBurst int     `env:"NOMINATIM_BURST" default:"10"`
}

// MCPConfig 配置 MCP 服务接入鉴权。
type MCPConfig struct {
	// Token 为访问 /mcp 所需的 Bearer Token。
	Token string `env:"MCP_TOKEN"`
}

func Load() (*Config, error) {
	// 本地开发读取 .env；文件不存在或容器内直接使用进程环境变量。
	_ = godotenv.Load()

	cfg, err := configuration.FromEnvAndDefault[Config]()
	if err != nil {
		return nil, fmt.Errorf("加载配置失败: %w", err)
	}
	cfg.normalize()

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) normalize() {
	c.HTTP.Addr = strings.TrimSpace(c.HTTP.Addr)
	c.Log.Level = strings.ToLower(strings.TrimSpace(c.Log.Level))
	c.Log.File = strings.TrimSpace(c.Log.File)
	c.Database.Host = strings.TrimSpace(c.Database.Host)
	c.Database.Port = strings.TrimSpace(c.Database.Port)
	c.Database.User = strings.TrimSpace(c.Database.User)
	c.Database.Password = strings.TrimSpace(c.Database.Password)
	c.Database.Name = strings.TrimSpace(c.Database.Name)
	c.Database.SSLMode = strings.TrimSpace(c.Database.SSLMode)
	c.MCP.Token = strings.TrimSpace(c.MCP.Token)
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
