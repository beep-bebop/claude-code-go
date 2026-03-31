package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// AuthConfig represents authentication configuration
type AuthConfig struct {
	APIKey         string `json:"api_key,omitempty" yaml:"api_key,omitempty"`
	AccessToken    string `json:"access_token,omitempty" yaml:"access_token,omitempty"`
	RefreshToken   string `json:"refresh_token,omitempty" yaml:"refresh_token,omitempty"`
	TokenType      string `json:"token_type,omitempty" yaml:"token_type,omitempty"`
	Email          string `json:"email,omitempty" yaml:"email,omitempty"`
	OrganizationID string `json:"organization_id,omitempty" yaml:"organization_id,omitempty"`
}

func main() {
	// API密钥
	apiKey := "sk-e92b008b2dc146b987bb0cc621052e7c"
	
	// 获取用户目录
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error getting home directory: %v\n", err)
		os.Exit(1)
	}
	
	// 创建配置目录
	configDir := filepath.Join(home, ".claude")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		fmt.Printf("Error creating config directory: %v\n", err)
		os.Exit(1)
	}
	
	// 创建认证配置
	auth := &AuthConfig{
		APIKey: apiKey,
	}
	
	// 保存认证信息
	authPath := filepath.Join(configDir, "auth.json")
	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling auth: %v\n", err)
		os.Exit(1)
	}
	
	if err := os.WriteFile(authPath, data, 0600); err != nil {
		fmt.Printf("Error writing auth file: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("✓ Authentication configured successfully!\n")
	fmt.Printf("  Auth file: %s\n", authPath)
	
	// 创建默认配置
	configPath := filepath.Join(configDir, "config.yaml")
	configContent := `model: deepseek-chat
base_url: https://api.deepseek.com/v1
max_tokens: 4096
temperature: 1.0
timeout: 60
stream: true
verbose: false
auto_save: true
max_conversations: 100
history_size: 1000
`
	
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		fmt.Printf("Error writing config file: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("✓ Configuration created successfully!\n")
	fmt.Printf("  Config file: %s\n", configPath)
	
	// 创建sessions目录
	sessionsDir := filepath.Join(configDir, "sessions")
	if err := os.MkdirAll(sessionsDir, 0755); err != nil {
		fmt.Printf("Error creating sessions directory: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("✓ Sessions directory created!\n")
	fmt.Printf("  Sessions dir: %s\n", sessionsDir)
	
	fmt.Println("\n✅ Setup complete! You can now run: go run ./cmd/claude")
}
