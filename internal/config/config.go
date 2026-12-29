package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ptrvsrg/litellm-memory-mcp/internal/keynorm"
)

const (
	defaultMCPPort     = 8080
	defaultHTTPTimeout = 15 * time.Second
	defaultLogLevel    = "info"
)

type Config struct {
	LiteLLMBaseURL  string
	LiteLLMAPIKey   string
	MemoryNamespace string
	MCPTransport    string
	MCPPort         int
	HTTPTimeout     time.Duration
	LogLevel        string
}

func LoadConfig() (Config, error) {
	baseURL, err := requiredEnv("LITELLM_BASE_URL")
	if err != nil {
		return Config{}, err
	}

	apiKey, err := requiredEnv("LITELLM_API_KEY")
	if err != nil {
		return Config{}, err
	}

	transport, err := loadTransport()
	if err != nil {
		return Config{}, err
	}

	port, err := loadPort()
	if err != nil {
		return Config{}, err
	}

	timeout, err := loadHTTPTimeout()
	if err != nil {
		return Config{}, err
	}

	level, err := loadLogLevel()
	if err != nil {
		return Config{}, err
	}

	namespace, err := keynorm.NormalizeSegment(os.Getenv("MEMORY_NAMESPACE"), "MEMORY_NAMESPACE", false)
	if err != nil {
		return Config{}, err
	}

	return Config{
		LiteLLMBaseURL:  strings.TrimRight(baseURL, "/"),
		LiteLLMAPIKey:   apiKey,
		MemoryNamespace: namespace,
		MCPTransport:    transport,
		MCPPort:         port,
		HTTPTimeout:     timeout,
		LogLevel:        level,
	}, nil
}

func requiredEnv(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}

	return value, nil
}

func loadTransport() (string, error) {
	transport := strings.ToLower(strings.TrimSpace(os.Getenv("MCP_TRANSPORT")))
	if transport == "" {
		return "stdio", nil
	}

	if transport != "stdio" && transport != "http" {
		return "", fmt.Errorf("MCP_TRANSPORT must be stdio or http")
	}

	return transport, nil
}

func loadPort() (int, error) {
	value := strings.TrimSpace(os.Getenv("MCP_PORT"))
	if value == "" {
		return defaultMCPPort, nil
	}

	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("MCP_PORT must be an integer between 1 and 65535")
	}

	return port, nil
}

func loadHTTPTimeout() (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv("HTTP_TIMEOUT"))
	if value == "" {
		return defaultHTTPTimeout, nil
	}

	timeout, err := time.ParseDuration(value)
	if err != nil || timeout <= 0 {
		return 0, fmt.Errorf("HTTP_TIMEOUT must be a positive duration")
	}

	return timeout, nil
}

func loadLogLevel() (string, error) {
	level := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	if level == "" {
		return defaultLogLevel, nil
	}

	switch level {
	case "debug", "info", "warn", "error":
		return level, nil
	default:
		return "", fmt.Errorf("LOG_LEVEL must be debug, info, warn, or error")
	}
}
