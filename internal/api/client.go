package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/claude-code-go/internal/config"
	"github.com/go-resty/resty/v2"
)

const (
	DefaultBaseURL = "https://api.deepseek.com/v1"
)

// Client represents the Claude API client
type Client struct {
	httpClient *resty.Client
	auth       *config.AuthConfig
	baseURL    string
}

// Message represents a message in the conversation
type Message struct {
	Role    string     `json:"role"`
	Content []Content  `json:"content"`
}

// Content represents content in a message
type Content struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Request represents an API request
type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
	System      string    `json:"system,omitempty"`
}

// Response represents an API response
type Response struct {
	ID           string       `json:"id"`
	Type         string       `json:"type"`
	Role         string       `json:"role"`
	Content      []Content    `json:"content"`
	Model        string       `json:"model"`
	StopReason   string       `json:"stop_reason"`
	StopSequence string       `json:"stop_sequence"`
	Usage        Usage        `json:"usage"`
}

// Usage represents token usage
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// StreamEvent represents a streaming event
type StreamEvent struct {
	Type         string       `json:"type"`
	Message      *Response    `json:"message,omitempty"`
	Index        int          `json:"index,omitempty"`
	ContentBlock *Content     `json:"content_block,omitempty"`
	Delta        *Delta       `json:"delta,omitempty"`
	Usage        *Usage       `json:"usage,omitempty"`
}

// Delta represents a delta in streaming
type Delta struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// NewClient creates a new Claude API client
func NewClient(auth *config.AuthConfig) *Client {
	// 获取配置
	cfg := config.GetConfig()
	
	baseURL := DefaultBaseURL
	if cfg.BaseURL != "" {
		baseURL = cfg.BaseURL
	}
	
	client := resty.New().
		SetBaseURL(baseURL).
		SetTimeout(time.Duration(cfg.Timeout) * time.Second).
		SetRetryCount(3).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(10 * time.Second)
	
	// 设置认证头 - DeepSeek使用Authorization: Bearer
	if auth.APIKey != "" {
		client.SetAuthToken(auth.APIKey)
	} else if auth.AccessToken != "" {
		client.SetAuthToken(auth.AccessToken)
	}
	
	// 设置必要的头
	client.SetHeader("Content-Type", "application/json")
	
	return &Client{
		httpClient: client,
		auth:       auth,
		baseURL:    baseURL,
	}
}

// SendMessage sends a message to Claude
func (c *Client) SendMessage(ctx context.Context, req *Request) (*Response, error) {
	resp, err := c.httpClient.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&Response{}).
		Post("/messages")
	
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	
	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.String())
	}
	
	return resp.Result().(*Response), nil
}

// StreamMessage sends a message and streams the response
func (c *Client) StreamMessage(ctx context.Context, req *Request, eventChan chan<- StreamEvent) error {
	req.Stream = true
	
	resp, err := c.httpClient.R().
		SetContext(ctx).
		SetBody(req).
		SetDoNotParseResponse(true).
		Post("/messages")
	
	if err != nil {
		return fmt.Errorf("API request failed: %w", err)
	}
	
	if resp.IsError() {
		return fmt.Errorf("API error: %s", resp.String())
	}
	
	defer resp.RawBody().Close()
	
	// 读取SSE流
	return c.readSSEStream(resp.RawBody(), eventChan)
}

// readSSEStream reads Server-Sent Events stream
func (c *Client) readSSEStream(reader io.Reader, eventChan chan<- StreamEvent) error {
	scanner := bufio.NewScanner(reader)
	
	var eventData strings.Builder
	
	for scanner.Scan() {
		line := scanner.Text()
		
		// 空行表示事件结束
		if line == "" {
			if eventData.Len() > 0 {
				event := eventData.String()
				
				// 解析事件
				if strings.HasPrefix(event, "data: ") {
					data := strings.TrimPrefix(event, "data: ")
					
					var streamEvent StreamEvent
					if err := json.Unmarshal([]byte(data), &streamEvent); err != nil {
						// 忽略解析错误,继续处理
						eventData.Reset()
						continue
					}
					
					eventChan <- streamEvent
				}
				
				eventData.Reset()
			}
			continue
		}
		
		eventData.WriteString(line)
		eventData.WriteString("\n")
	}
	
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading stream: %w", err)
	}
	
	return nil
}

// SetBaseURL sets a custom base URL
func (c *Client) SetBaseURL(url string) {
	c.baseURL = url
	c.httpClient.SetBaseURL(url)
}

// SetTimeout sets the HTTP timeout
func (c *Client) SetTimeout(timeout time.Duration) {
	c.httpClient.SetTimeout(timeout)
}

// SetProxy sets HTTP proxy
func (c *Client) SetProxy(proxyURL string) error {
	c.httpClient.SetProxy(proxyURL)
	return nil
}
