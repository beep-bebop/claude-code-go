package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// 简化的API结构
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
}

type Response struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

var (
	apiKey  = "sk-e92b008b2dc146b987bb0cc621052e7c"
	baseURL = "https://api.deepseek.com/v1"
	model   = "deepseek-chat"
)

func main() {
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║   Claude Code Go - Demo Version       ║")
	fmt.Println("║   Powered by DeepSeek API             ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Println()

	// 测试API连接
	fmt.Println("📡 Testing API connection...")
	if err := testAPI(); err != nil {
		fmt.Printf("❌ API test failed: %v\n", err)
		return
	}
	fmt.Println("✅ API connection successful!")
	fmt.Println()

	// 测试工具
	fmt.Println("🔧 Testing tools...")
	testTools()
	fmt.Println()

	// 启动交互式对话
	fmt.Println("💬 Starting interactive chat...")
	fmt.Println("Type 'exit' to quit, 'help' for commands")
	fmt.Println(strings.Repeat("-", 50))
	
	startInteractiveChat()
}

func testAPI() error {
	messages := []Message{
		{Role: "user", Content: "Say 'Hello, I am ready!' in one line."},
	}
	
	_, err := callAPI(messages, false)
	return err
}

func callAPI(messages []Message, stream bool) (string, error) {
	req := Request{
		Model:       model,
		Messages:    messages,
		MaxTokens:   4096,
		Temperature: 1.0,
		Stream:      stream,
	}
	
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	
	// 使用curl调用API (简单方式)
	tmpFile := filepath.Join(os.TempDir(), "request.json")
	if err := os.WriteFile(tmpFile, reqBody, 0644); err != nil {
		return "", err
	}
	defer os.Remove(tmpFile)
	
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("curl", "-s", "-X", "POST",
			"-H", "Content-Type: application/json",
			"-H", "Authorization: Bearer "+apiKey,
			"-d", "@"+tmpFile,
			baseURL+"/chat/completions")
	} else {
		cmd = exec.Command("curl", "-s", "-X", "POST",
			"-H", "Content-Type: application/json",
			"-H", "Authorization: Bearer "+apiKey,
			"-d", "@"+tmpFile,
			baseURL+"/chat/completions")
	}
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("curl error: %v", err)
	}
	
	var resp Response
	if err := json.Unmarshal(output, &resp); err != nil {
		return "", fmt.Errorf("parse error: %v", err)
	}
	
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response choices")
	}
	
	return resp.Choices[0].Message.Content, nil
}

func testTools() {
	// 测试文件读取
	fmt.Println("  📖 Testing file read tool...")
	content, err := readFile("go.mod")
	if err != nil {
		fmt.Printf("    ⚠️  Read failed: %v\n", err)
	} else {
		lines := strings.Split(content, "\n")
		if len(lines) > 0 {
			fmt.Printf("    ✅ Read success: %d lines\n", len(lines))
		}
	}
	
	// 测试bash工具
	fmt.Println("  💻 Testing bash tool...")
	result, err := executeCommand("echo 'Hello from bash'")
	if err != nil {
		fmt.Printf("    ⚠️  Bash failed: %v\n", err)
	} else {
		fmt.Printf("    ✅ Bash success: %s\n", strings.TrimSpace(result))
	}
	
	// 测试glob工具
	fmt.Println("  🔍 Testing glob tool...")
	files, err := findFiles("*.go")
	if err != nil {
		fmt.Printf("    ⚠️  Glob failed: %v\n", err)
	} else {
		fmt.Printf("    ✅ Glob success: found %d .go files\n", len(files))
	}
}

func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func executeCommand(cmd string) (string, error) {
	var execCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		execCmd = exec.Command("powershell", "-Command", cmd)
	} else {
		execCmd = exec.Command("bash", "-c", cmd)
	}
	
	output, err := execCmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func findFiles(pattern string) ([]string, error) {
	var files []string
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			matched, err := filepath.Match(pattern, filepath.Base(path))
			if err == nil && matched {
				files = append(files, path)
			}
		}
		return nil
	})
	return files, err
}

func startInteractiveChat() {
	reader := bufio.NewReader(os.Stdin)
	messages := make([]Message, 0)
	
	for {
		fmt.Print("\n\033[36mYou:\033[0m ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		
		if input == "" {
			continue
		}
		
		if input == "exit" || input == "quit" {
			fmt.Println("\n👋 Goodbye!")
			break
		}
		
		if input == "help" {
			printHelp()
			continue
		}
		
		if input == "clear" {
			messages = make([]Message, 0)
			fmt.Println("🧹 Conversation cleared!")
			continue
		}
		
		if strings.HasPrefix(input, "/read ") {
			filePath := strings.TrimPrefix(input, "/read ")
			content, err := readFile(filePath)
			if err != nil {
				fmt.Printf("❌ Error: %v\n", err)
			} else {
				fmt.Printf("📄 File content (%s):\n%s\n", filePath, content)
			}
			continue
		}
		
		if strings.HasPrefix(input, "/bash ") {
			cmd := strings.TrimPrefix(input, "/bash ")
			result, err := executeCommand(cmd)
			if err != nil {
				fmt.Printf("❌ Error: %v\n", err)
			} else {
				fmt.Printf("💻 Output:\n%s\n", result)
			}
			continue
		}
		
		// 添加用户消息
		messages = append(messages, Message{Role: "user", Content: input})
		
		// 调用API
		fmt.Print("\n\033[32mClaude:\033[0m ")
		response, err := callAPI(messages, false)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			// 移除失败的消息
			messages = messages[:len(messages)-1]
			continue
		}
		
		// 显示响应
		fmt.Println(response)
		
		// 添加助手消息
		messages = append(messages, Message{Role: "assistant", Content: response})
		
		// 限制历史长度
		if len(messages) > 20 {
			messages = messages[len(messages)-20:]
		}
	}
}

func printHelp() {
	fmt.Println(`
Available commands:
  /read <file>  - Read a file
  /bash <cmd>   - Execute a bash command
  /glob <pattern> - Find files matching pattern
  clear         - Clear conversation history
  help          - Show this help
  exit/quit     - Exit the program

Examples:
  /read main.go
  /bash ls -la
  /glob *.go
  How do I read a file in Go?
`)
}
