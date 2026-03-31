package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type Response struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func main() {
	apiKey := "sk-e92b008b2dc146b987bb0cc621052e7c"
	baseURL := "https://api.deepseek.com/v1/chat/completions"
	
	fmt.Println("🚀 Testing DeepSeek API...")
	
	req := Request{
		Model: "deepseek-chat",
		Messages: []Message{
			{Role: "user", Content: "Say 'Hello! I am DeepSeek AI and I am ready to help!'"},
		},
		Stream: false,
	}
	
	body, _ := json.Marshal(req)
	
	httpReq, _ := http.NewRequest("POST", baseURL, strings.NewReader(string(body)))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	
	respBody, _ := io.ReadAll(resp.Body)
	
	var response Response
	json.Unmarshal(respBody, &response)
	
	if len(response.Choices) > 0 {
		fmt.Println("✅ API Connection Successful!")
		fmt.Printf("\n🤖 DeepSeek Response:\n%s\n", response.Choices[0].Message.Content)
	} else {
		fmt.Printf("❌ Unexpected response: %s\n", string(respBody))
	}
}
