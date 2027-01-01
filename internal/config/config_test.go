package config

import "testing"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"HTTP_ADDR",
		"LOG_LEVEL",
		"LOG_FILE",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
		"NOMINATIM_RPS",
		"NOMINATIM_BURST",
		"MCP_TOKEN",
	} {
		t.Setenv(key, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_USER", "oyasumi")
	t.Setenv("MCP_TOKEN", "token")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != ":18848" ||
		cfg.Log.Level != "info" ||
		cfg.Log.File != "logs/oyasumi.log" ||
		cfg.Database.Port != "5432" ||
		cfg.Database.Name != "oyasumi" ||
		cfg.Database.SSLMode != "disable" ||
		cfg.RateLimit.NominatimRPS != 5 ||
		cfg.RateLimit.NominatimBurst != 10 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	clearEnv(t)
	t.Setenv("HTTP_ADDR", " :19000 ")
	t.Setenv("LOG_LEVEL", "DEBUG")
	t.Setenv("LOG_FILE", " /var/log/oyasumi.log ")
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "15432")
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("DB_NAME", "custom")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("NOMINATIM_RPS", "2.5")
	t.Setenv("NOMINATIM_BURST", "20")
	t.Setenv("MCP_TOKEN", "secret")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != ":19000" ||
		cfg.Log.Level != "debug" ||
		cfg.Log.File != "/var/log/oyasumi.log" ||
		cfg.Database.Host != "db" ||
		cfg.Database.Port != "15432" ||
		cfg.Database.User != "user" ||
		cfg.Database.Password != "pass" ||
		cfg.Database.Name != "custom" ||
		cfg.Database.SSLMode != "require" ||
		cfg.RateLimit.NominatimRPS != 2.5 ||
		cfg.RateLimit.NominatimBurst != 20 ||
		cfg.MCP.Token != "secret" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestLoadValidation(t *testing.T) {
	clearEnv(t)
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_USER", "oyasumi")
	t.Setenv("MCP_TOKEN", "token")
	t.Setenv("NOMINATIM_RPS", "abc")

	if _, err := Load(); err == nil {
		t.Fatal("expected validation error for invalid NOMINATIM_RPS")
	}
}
