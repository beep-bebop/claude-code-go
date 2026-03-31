package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// API structures
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
	Stream      bool      `json:"stream"`
}

type Response struct {
	ID      string `json:"id"`
	Choices []struct {
		Index        int     `json:"index"`
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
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
	printBanner()
	startInteractiveMode()
}

func printBanner() {
	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════╗")
	fmt.Println("║     Claude Code Go - Interactive Mode            ║")
	fmt.Println("║     Powered by DeepSeek API                      ║")
	fmt.Println("╠═══════════════════════════════════════════════════╣")
	fmt.Println("║  Commands:                                       ║")
	fmt.Println("║    /read <file>    - Read file contents          ║")
	fmt.Println("║    /write <file>   - Write to file               ║")
	fmt.Println("║    /bash <cmd>     - Execute bash command        ║")
	fmt.Println("║    /grep <pattern> - Search in files             ║")
	fmt.Println("║    /glob <pattern> - Find files                  ║")
	fmt.Println("║    /clear          - Clear conversation          ║")
	fmt.Println("║    /help           - Show help                   ║")
	fmt.Println("║    /exit           - Exit program                ║")
	fmt.Println("╚═══════════════════════════════════════════════════╝")
	fmt.Println()
}

func startInteractiveMode() {
	reader := bufio.NewReader(os.Stdin)
	messages := make([]Message, 0)
	
	for {
		fmt.Print("\n\033[36m➜ You:\033[0m ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		
		if input == "" {
			continue
		}
		
		// 处理特殊命令
		if strings.HasPrefix(input, "/") {
			handleCommand(input, &messages)
			continue
		}
		
		if input == "exit" || input == "quit" {
			fmt.Println("\n👋 Goodbye! Have a great day!")
			break
		}
		
		// 添加用户消息
		messages = append(messages, Message{Role: "user", Content: input})
		
		// 调用API
		fmt.Print("\n\033[32m➜ DeepSeek:\033[0m ")
		response, err := callDeepSeekAPI(messages)
		if err != nil {
			fmt.Printf("\033[31m❌ Error: %v\033[0m\n", err)
			messages = messages[:len(messages)-1] // 移除失败的消息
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

func handleCommand(cmd string, messages *[]Message) {
	parts := strings.SplitN(cmd, " ", 2)
	command := parts[0]
	args := ""
	if len(parts) > 1 {
		args = parts[1]
	}
	
	switch command {
	case "/read":
		if args == "" {
			fmt.Println("❌ Usage: /read <file_path>")
			return
		}
		content, err := readFile(args)
		if err != nil {
			fmt.Printf("❌ Error reading file: %v\n", err)
			return
		}
		fmt.Printf("\n📄 File: %s\n", args)
		fmt.Println(strings.Repeat("-", 50))
		fmt.Println(content)
		
	case "/write":
		parts := strings.SplitN(args, " ", 2)
		if len(parts) < 2 {
			fmt.Println("❌ Usage: /write <file_path> <content>")
			return
		}
		filePath, content := parts[0], parts[1]
		if err := writeFile(filePath, content); err != nil {
			fmt.Printf("❌ Error writing file: %v\n", err)
			return
		}
		fmt.Printf("✅ File written successfully: %s\n", filePath)
		
	case "/bash":
		if args == "" {
			fmt.Println("❌ Usage: /bash <command>")
			return
		}
		output, err := executeBash(args)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			return
		}
		fmt.Printf("\n💻 Output:\n%s\n", output)
		
	case "/grep":
		if args == "" {
			fmt.Println("❌ Usage: /grep <pattern>")
			return
		}
		results, err := grepFiles(args)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			return
		}
		fmt.Printf("\n🔍 Found %d matches:\n", len(results))
		for _, result := range results {
			fmt.Printf("  %s\n", result)
		}
		
	case "/glob":
		if args == "" {
			fmt.Println("❌ Usage: /glob <pattern>")
			return
		}
		files, err := globFiles(args)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			return
		}
		fmt.Printf("\n📁 Found %d files:\n", len(files))
		for _, file := range files {
			fmt.Printf("  %s\n", file)
		}
		
	case "/clear":
		*messages = make([]Message, 0)
		fmt.Println("🧹 Conversation cleared!")
		
	case "/help":
		printBanner()
		
	case "/exit", "/quit":
		fmt.Println("\n👋 Goodbye!")
		os.Exit(0)
		
	default:
		fmt.Printf("❌ Unknown command: %s\n", command)
		fmt.Println("Type /help to see available commands")
	}
}

func callDeepSeekAPI(messages []Message) (string, error) {
	req := Request{
		Model:       model,
		Messages:    messages,
		MaxTokens:   4096,
		Temperature: 1.0,
		Stream:      false,
	}
	
	reqBody, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	
	httpReq, err := http.NewRequest("POST", baseURL+"/chat/completions", strings.NewReader(string(reqBody)))
	if err != nil {
		return "", err
	}
	
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	var response Response
	if err := json.Unmarshal(body, &response); err != nil {
		return "", err
	}
	
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no response from API")
	}
	
	return response.Choices[0].Message.Content, nil
}

// Tool implementations
func readFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeFile(path, content string) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func executeBash(cmd string) (string, error) {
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

func grepFiles(pattern string) ([]string, error) {
	results := make([]string, 0)
	
	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if strings.Contains(line, pattern) {
				results = append(results, fmt.Sprintf("%s:%d: %s", path, i+1, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	
	return results, err
}

func globFiles(pattern string) ([]string, error) {
	files := make([]string, 0)
	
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
