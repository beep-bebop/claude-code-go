package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Config represents the application configuration
type Config struct {
	Model            string                 `json:"model" yaml:"model"`
	BaseURL          string                 `json:"base_url" yaml:"base_url"`
	MaxTokens        int                    `json:"max_tokens" yaml:"max_tokens"`
	Temperature      float64                `json:"temperature" yaml:"temperature"`
	Timeout          int                    `json:"timeout" yaml:"timeout"`
	AutoSave         bool                   `json:"auto_save" yaml:"auto_save"`
	Stream           bool                   `json:"stream" yaml:"stream"`
	Verbose          bool                   `json:"verbose" yaml:"verbose"`
	MaxConversations int                    `json:"max_conversations" yaml:"max_conversations"`
	HistorySize      int                    `json:"history_size" yaml:"history_size"`
	Plugins          map[string]PluginConfig `json:"plugins" yaml:"plugins"`
}

// PluginConfig represents plugin configuration
type PluginConfig struct {
	Enabled  bool                   `json:"enabled" yaml:"enabled"`
	Settings map[string]interface{} `json:"settings" yaml:"settings"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	APIKey         string `json:"api_key,omitempty" yaml:"api_key,omitempty"`
	AccessToken    string `json:"access_token,omitempty" yaml:"access_token,omitempty"`
	RefreshToken   string `json:"refresh_token,omitempty" yaml:"refresh_token,omitempty"`
	TokenType      string `json:"token_type,omitempty" yaml:"token_type,omitempty"`
	Email          string `json:"email,omitempty" yaml:"email,omitempty"`
	OrganizationID string `json:"organization_id,omitempty" yaml:"organization_id,omitempty"`
}

var (
	configDir      string
	configCache    *Config
	authCache      *AuthConfig
	configMutex    sync.RWMutex
	authMutex      sync.RWMutex
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	configDir = filepath.Join(home, ".claude")
}

// GetConfigDir returns the configuration directory
func GetConfigDir() string {
	return configDir
}

// GetConfig returns the current configuration
func GetConfig() *Config {
	configMutex.RLock()
	if configCache != nil {
		defer configMutex.RUnlock()
		return configCache
	}
	configMutex.RUnlock()
	
	// 加载配置
	configMutex.Lock()
	defer configMutex.Unlock()
	
	if configCache != nil {
		return configCache
	}
	
	configCache = loadConfig()
	return configCache
}

// loadConfig loads configuration from file
func loadConfig() *Config {
	configPath := filepath.Join(configDir, "config.yaml")
	
	// 如果配置文件不存在,返回默认配置
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return getDefaultConfig()
	}
	
	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Printf("Error reading config file: %v\n", err)
		return getDefaultConfig()
	}
	
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		fmt.Printf("Error parsing config file: %v\n", err)
		return getDefaultConfig()
	}
	
	return &cfg
}

// getDefaultConfig returns default configuration
func getDefaultConfig() *Config {
	return &Config{
		Model:            "deepseek-chat",
		BaseURL:          "https://api.deepseek.com/v1",
		MaxTokens:        4096,
		Temperature:      1.0,
		Timeout:          60,
		AutoSave:         true,
		Stream:           true,
		Verbose:          false,
		MaxConversations: 100,
		HistorySize:      1000,
		Plugins:          make(map[string]PluginConfig),
	}
}

// SaveConfig saves configuration to file
func SaveConfig(cfg *Config) error {
	configMutex.Lock()
	defer configMutex.Unlock()
	
	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("error creating config directory: %w", err)
	}
	
	configPath := filepath.Join(configDir, "config.yaml")
	
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling config: %w", err)
	}
	
	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("error writing config file: %w", err)
	}
	
	configCache = cfg
	return nil
}

// GetAuth returns the current authentication configuration
func GetAuth() *AuthConfig {
	authMutex.RLock()
	if authCache != nil {
		defer authMutex.RUnlock()
		return authCache
	}
	authMutex.RUnlock()
	
	// 加载认证配置
	authMutex.Lock()
	defer authMutex.Unlock()
	
	if authCache != nil {
		return authCache
	}
	
	authCache = loadAuth()
	return authCache
}

// loadAuth loads authentication from file
func loadAuth() *AuthConfig {
	authPath := filepath.Join(configDir, "auth.json")
	
	if _, err := os.Stat(authPath); os.IsNotExist(err) {
		return nil
	}
	
	data, err := os.ReadFile(authPath)
	if err != nil {
		fmt.Printf("Error reading auth file: %v\n", err)
		return nil
	}
	
	var auth AuthConfig
	if err := json.Unmarshal(data, &auth); err != nil {
		fmt.Printf("Error parsing auth file: %v\n", err)
		return nil
	}
	
	return &auth
}

// SaveAuth saves authentication to file
func SaveAuth(auth *AuthConfig) error {
	authMutex.Lock()
	defer authMutex.Unlock()
	
	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("error creating config directory: %w", err)
	}
	
	authPath := filepath.Join(configDir, "auth.json")
	
	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling auth: %w", err)
	}
	
	if err := os.WriteFile(authPath, data, 0600); err != nil {
		return fmt.Errorf("error writing auth file: %w", err)
	}
	
	authCache = auth
	return nil
}

// ClearAuth clears authentication
func ClearAuth() error {
	authMutex.Lock()
	defer authMutex.Unlock()
	
	authPath := filepath.Join(configDir, "auth.json")
	
	if err := os.Remove(authPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("error removing auth file: %w", err)
	}
	
	authCache = nil
	return nil
}
