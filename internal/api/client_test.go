package api

import (
	"context"
	"testing"
)

func TestNewClient(t *testing.T) {
	auth := &AuthConfig{
		APIKey: "test-api-key",
	}
	
	client := NewClient(auth)
	
	if client == nil {
		t.Fatal("client should not be nil")
	}
	
	if client.auth != auth {
		t.Error("client auth should match provided auth")
	}
}

func TestClient_SetBaseURL(t *testing.T) {
	auth := &AuthConfig{
		APIKey: "test-api-key",
	}
	
	client := NewClient(auth)
	customURL := "https://custom.api.com/v1"
	
	client.SetBaseURL(customURL)
	
	if client.baseURL != customURL {
		t.Errorf("baseURL = %s, want %s", client.baseURL, customURL)
	}
}

func TestClient_SetTimeout(t *testing.T) {
	auth := &AuthConfig{
		APIKey: "test-api-key",
	}
	
	client := NewClient(auth)
	
	// This should not panic
	client.SetTimeout(30)
}

func TestRequest_Structure(t *testing.T) {
	req := &Request{
		Model: "claude-3-opus-20240229",
		Messages: []Message{
			{
				Role: "user",
				Content: []Content{
					{
						Type: "text",
						Text: "Hello",
					},
				},
			},
		},
		MaxTokens:   4096,
		Temperature: 1.0,
		Stream:      false,
	}
	
	if req.Model != "claude-3-opus-20240229" {
		t.Errorf("Model = %s, want claude-3-opus-20240229", req.Model)
	}
	
	if len(req.Messages) != 1 {
		t.Errorf("Messages length = %d, want 1", len(req.Messages))
	}
	
	if req.Messages[0].Role != "user" {
		t.Errorf("Message role = %s, want user", req.Messages[0].Role)
	}
}

func TestResponse_Structure(t *testing.T) {
	resp := &Response{
		ID:   "msg_123",
		Type: "message",
		Role: "assistant",
		Content: []Content{
			{
				Type: "text",
				Text: "Hello! How can I help you?",
			},
		},
		Model:      "claude-3-opus-20240229",
		StopReason: "end_turn",
		Usage: Usage{
			InputTokens:  10,
			OutputTokens: 20,
		},
	}
	
	if resp.ID != "msg_123" {
		t.Errorf("ID = %s, want msg_123", resp.ID)
	}
	
	if resp.Role != "assistant" {
		t.Errorf("Role = %s, want assistant", resp.Role)
	}
	
	if resp.Usage.InputTokens != 10 {
		t.Errorf("InputTokens = %d, want 10", resp.Usage.InputTokens)
	}
}

func TestStreamEvent_Structure(t *testing.T) {
	event := &StreamEvent{
		Type: "content_block_delta",
		Index: 0,
		Delta: &Delta{
			Type: "text_delta",
			Text: "Hello",
		},
	}
	
	if event.Type != "content_block_delta" {
		t.Errorf("Type = %s, want content_block_delta", event.Type)
	}
	
	if event.Delta.Text != "Hello" {
		t.Errorf("Delta.Text = %s, want Hello", event.Delta.Text)
	}
}

// Note: SendMessage and StreamMessage tests would require mocking HTTP server
// or using a test server. For production, consider using httptest.Server
