package config

import (
	"testing"
)

func TestLoadConfig_Defaults(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("PORT", "")
	t.Setenv("SANDBOX_TIMEOUT", "")
	t.Setenv("MAX_RETRIES", "")
	t.Setenv("DB_PATH", "")

	cfg := Load()
	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.SandboxTimeout != 30 {
		t.Errorf("expected default sandbox timeout 30, got %d", cfg.SandboxTimeout)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("expected default max retries 3, got %d", cfg.MaxRetries)
	}
	if cfg.DBPath != "./data/goforge.db" {
		t.Errorf("expected default db path, got %s", cfg.DBPath)
	}
}

func TestLoadConfig_FromEnv(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("PORT", "9090")

	cfg := Load()
	if cfg.AnthropicAPIKey != "test-key" {
		t.Errorf("expected test-key, got %s", cfg.AnthropicAPIKey)
	}
	if cfg.Port != "9090" {
		t.Errorf("expected 9090, got %s", cfg.Port)
	}
}
