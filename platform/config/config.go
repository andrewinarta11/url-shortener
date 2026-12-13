package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port    string
	BaseURL string
}

func Load() (Config, error) {
	port := getEnv("PORT", "8080")
	baseURL := strings.TrimRight(
		getEnv("BASE_URL", "http://localhost:"+port),
		"/",
	)

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("invalid PORT: %q", port)
	}

	parsed, err := url.ParseRequestURI(baseURL)
	if err != nil ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") ||
		parsed.Hostname() == "" {
		return Config{}, fmt.Errorf("invalid BASE_URL: %q", baseURL)
	}

	return Config{
		Port:    port,
		BaseURL: baseURL,
	}, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}
