package config

import "os"

type Config struct {
	Port           string
	APIKey         string
	AuthStore      string
	CLIProxyBinary string
	GeminiRegion   string
	GeminiProject  string
	Debug          bool
	AllowOrigins   []string
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		APIKey:         getEnv("API_KEY", "dev-key-123"),
		AuthStore:      getEnv("AUTH_STORE", "./auths"),
		CLIProxyBinary: getEnv("CLIPROXY_BINARY", "./libs/CLIProxyAPI"),
		GeminiRegion:   getEnv("GEMINI_REGION", "us-central1"),
		GeminiProject:  getEnv("GEMINI_PROJECT", ""),
		Debug:          getEnv("DEBUG", "false") == "true",
		AllowOrigins:   []string{getEnv("CORS_ORIGIN", "http://localhost:5173")},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
