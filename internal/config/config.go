package config

import "os"

type Config struct {
	AnthropicAPIKey string
	Port            string
	SandboxTimeout  int
	MaxRetries      int
	DBPath          string
}

func Load() Config {
	return Config{
		Port:            getEnv("PORT", "8080"),
		SandboxTimeout:  getEnvInt("SANDBOX_TIMEOUT", 30),
		MaxRetries:      getEnvInt("MAX_RETRIES", 3),
		DBPath:          getEnv("DB_PATH", "./data/goforge.db"),
		AnthropicAPIKey: os.Getenv("ANTHROPIC_API_KEY"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n := 0
	for _, c := range v {
		if c < '0' || c > '9' {
			return fallback
		}
		n = n*10 + int(c-'0')
	}
	return n
}