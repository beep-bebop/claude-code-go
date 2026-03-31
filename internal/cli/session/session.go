package session

import (
	"fmt"
	"os"

	"github.com/claude-code-go/internal/agent"
	"github.com/claude-code-go/internal/api"
	"github.com/claude-code-go/internal/config"
	"github.com/claude-code-go/internal/ui"
)

// StartInteractive starts an interactive session
func StartInteractive() {
	// 检查认证
	auth := config.GetAuth()
	if auth == nil || auth.APIKey == "" {
		fmt.Println("Error: Not authenticated. Please run 'claude auth login' first.")
		os.Exit(1)
	}
	
	// 创建API客户端
	client := api.NewClient(auth)
	
	// 创建代理协调器
	coordinator := agent.NewCoordinator(client)
	
	// 启动UI
	ui := ui.NewUI(coordinator)
	if err := ui.Start(); err != nil {
		fmt.Printf("Error starting UI: %v\n", err)
		os.Exit(1)
	}
}

// ExecuteQuery executes a single query
func ExecuteQuery(query string) {
	// 检查认证
	auth := config.GetAuth()
	if auth == nil || auth.APIKey == "" {
		fmt.Println("Error: Not authenticated. Please run 'claude auth login' first.")
		os.Exit(1)
	}
	
	// 创建API客户端
	client := api.NewClient(auth)
	
	// 创建代理协调器
	coordinator := agent.NewCoordinator(client)
	
	// 执行查询
	response, err := coordinator.ExecuteQuery(query)
	if err != nil {
		fmt.Printf("Error executing query: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println(response)
}
