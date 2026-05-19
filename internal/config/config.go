package config

import "os"

type Config struct {
	APIServerURL              string
	AuthMode                  string // "api_token" or "github"
	APIToken                  string
	GitHubPersonalAccessToken string
}

func Load() *Config {
	return &Config{
		APIServerURL:              getEnv("GOODNEWSRING_API_URL", "http://localhost:8080"),
		AuthMode:                  getEnv("GOODNEWSRING_AUTH_MODE", "api_token"),
		APIToken:                  getEnv("GOODNEWSRING_API_TOKEN", ""),
		GitHubPersonalAccessToken: getEnv("GITHUB_PERSONAL_ACCESS_TOKEN", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
