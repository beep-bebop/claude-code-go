package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/claude-code-go/internal/api"
	"github.com/claude-code-go/internal/config"
	"github.com/claude-code-go/internal/tools"
)

// Coordinator manages agent interactions
type Coordinator struct {
	client      *api.Client
	tools       map[string]tools.Tool
	session     *Session
	messageChan chan Message
	mu          sync.RWMutex
}

// Message represents an agent message
type Message struct {
	Type      string      `json:"type"`
	Content   string      `json:"content"`
	Timestamp time.Time   `json:"timestamp"`
	Metadata  interface{} `json:"metadata,omitempty"`
}

// Session represents an agent session
type Session struct {
	ID        string         `json:"id"`
	Messages  []api.Message  `json:"messages"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Context   map[string]interface{} `json:"context,omitempty"`
}

// NewCoordinator creates a new agent coordinator
func NewCoordinator(client *api.Client) *Coordinator {
	c := &Coordinator{
		client:      client,
		tools:       make(map[string]tools.Tool),
		messageChan: make(chan Message, 100),
	}
	
	// 注册内置工具
	c.registerBuiltinTools()
	
	// 加载或创建会话
	c.loadOrCreateSession()
	
	return c
}

// registerBuiltinTools registers built-in tools
func (c *Coordinator) registerBuiltinTools() {
	c.tools["read"] = tools.NewFileReadTool()
	c.tools["write"] = tools.NewFileWriteTool()
	c.tools["edit"] = tools.NewFileEditTool()
	c.tools["bash"] = tools.NewBashTool()
	c.tools["grep"] = tools.NewGrepTool()
	c.tools["glob"] = tools.NewGlobTool()
}

// ExecuteQuery executes a single query
func (c *Coordinator) ExecuteQuery(query string) (string, error) {
	ctx := context.Background()
	return c.ExecuteQueryWithContext(ctx, query)
}

// ExecuteQueryWithContext executes a query with context
func (c *Coordinator) ExecuteQueryWithContext(ctx context.Context, query string) (string, error) {
	// 添加用户消息
	c.session.Messages = append(c.session.Messages, api.Message{
		Role: "user",
		Content: []api.Content{
			{
				Type: "text",
				Text: query,
			},
		},
	})
	
	// 构建请求
	cfg := config.GetConfig()
	req := &api.Request{
		Model:       cfg.Model,
		Messages:    c.session.Messages,
		MaxTokens:   cfg.MaxTokens,
		Temperature: cfg.Temperature,
	}
	
	// 发送消息
	resp, err := c.client.SendMessage(ctx, req)
	if err != nil {
		return "", fmt.Errorf("failed to send message: %w", err)
	}
	
	// 添加助手回复
	c.session.Messages = append(c.session.Messages, api.Message{
		Role:    "assistant",
		Content: resp.Content,
	})
	
	// 提取文本内容
	var result strings.Builder
	for _, content := range resp.Content {
		if content.Type == "text" {
			result.WriteString(content.Text)
		}
	}
	
	// 保存会话
	c.saveSession()
	
	return result.String(), nil
}

// StreamQuery executes a query with streaming
func (c *Coordinator) StreamQuery(ctx context.Context, query string, eventChan chan<- api.StreamEvent) error {
	// 添加用户消息
	c.session.Messages = append(c.session.Messages, api.Message{
		Role: "user",
		Content: []api.Content{
			{
				Type: "text",
				Text: query,
			},
		},
	})
	
	// 构建请求
	cfg := config.GetConfig()
	req := &api.Request{
		Model:       cfg.Model,
		Messages:    c.session.Messages,
		MaxTokens:   cfg.MaxTokens,
		Temperature: cfg.Temperature,
	}
	
	// 流式发送
	streamChan := make(chan api.StreamEvent, 100)
	
	go func() {
		defer close(streamChan)
		if err := c.client.StreamMessage(ctx, req, streamChan); err != nil {
			eventChan <- api.StreamEvent{
				Type: "error",
				Delta: &api.Delta{
					Text: err.Error(),
				},
			}
		}
	}()
	
	// 处理流式事件
	var assistantContent []api.Content
	var currentText strings.Builder
	
	for event := range streamChan {
		eventChan <- event
		
		switch event.Type {
		case "content_block_delta":
			if event.Delta != nil && event.Delta.Type == "text_delta" {
				currentText.WriteString(event.Delta.Text)
			}
		case "content_block_stop":
			if currentText.Len() > 0 {
				assistantContent = append(assistantContent, api.Content{
					Type: "text",
					Text: currentText.String(),
				})
				currentText.Reset()
			}
		case "message_stop":
			// 添加助手消息到会话
			if len(assistantContent) > 0 {
				c.session.Messages = append(c.session.Messages, api.Message{
					Role:    "assistant",
					Content: assistantContent,
				})
				c.saveSession()
			}
		}
	}
	
	return nil
}

// ExecuteTool executes a tool
func (c *Coordinator) ExecuteTool(name string, params map[string]interface{}) (interface{}, error) {
	tool, exists := c.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool '%s' not found", name)
	}
	
	return tool.Execute(params)
}

// GetMessageChan returns the message channel
func (c *Coordinator) GetMessageChan() <-chan Message {
	return c.messageChan
}

// loadOrCreateSession loads or creates a session
func (c *Coordinator) loadOrCreateSession() {
	sessionPath := filepath.Join(config.GetConfigDir(), "sessions", "current.json")
	
	// 尝试加载现有会话
	if data, err := os.ReadFile(sessionPath); err == nil {
		var session Session
		if err := json.Unmarshal(data, &session); err == nil {
			c.session = &session
			return
		}
	}
	
	// 创建新会话
	c.session = &Session{
		ID:        generateSessionID(),
		Messages:  make([]api.Message, 0),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Context:   make(map[string]interface{}),
	}
}

// saveSession saves the current session
func (c *Coordinator) saveSession() error {
	c.session.UpdatedAt = time.Now()
	
	sessionPath := filepath.Join(config.GetConfigDir(), "sessions", "current.json")
	
	// 确保目录存在
	if err := os.MkdirAll(filepath.Dir(sessionPath), 0755); err != nil {
		return fmt.Errorf("failed to create session directory: %w", err)
	}
	
	data, err := json.MarshalIndent(c.session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}
	
	if err := os.WriteFile(sessionPath, data, 0644); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}
	
	return nil
}

// generateSessionID generates a unique session ID
func generateSessionID() string {
	return fmt.Sprintf("session_%d", time.Now().UnixNano())
}
