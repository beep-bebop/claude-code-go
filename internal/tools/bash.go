package tools

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// BashTool executes bash commands
type BashTool struct {
	BaseTool
}

// NewBashTool creates a new bash tool
func NewBashTool() *BashTool {
	return &BashTool{
		BaseTool: BaseTool{
			name:        "bash",
			description: "Execute a bash command",
			parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"command": map[string]interface{}{
						"type":        "string",
						"description": "The command to execute",
					},
					"timeout": map[string]interface{}{
						"type":        "integer",
						"description": "Timeout in seconds",
					},
					"cwd": map[string]interface{}{
						"type":        "string",
						"description": "Working directory",
					},
				},
				"required": []string{"command"},
			},
		},
	}
}

// Execute executes a bash command
func (t *BashTool) Execute(params map[string]interface{}) (interface{}, error) {
	command, err := GetStringParam(params, "command", true)
	if err != nil {
		return nil, err
	}
	
	timeout, _ := GetIntParam(params, "timeout", false)
	if timeout == 0 {
		timeout = 60 // 默认60秒
	}
	
	cwd, _ := GetStringParam(params, "cwd", false)
	
	// 创建命令
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("powershell", "-Command", command)
	} else {
		cmd = exec.Command("bash", "-c", command)
	}
	
	// 设置工作目录
	if cwd != "" {
		cmd.Dir = cwd
	}
	
	// 设置环境变量
	cmd.Env = os.Environ()
	
	// 捕获输出
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	// 启动命令
	startTime := time.Now()
	err = cmd.Start()
	if err != nil {
		return nil, fmt.Errorf("failed to start command: %w", err)
	}
	
	// 等待命令完成或超时
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	
	select {
	case <-time.After(time.Duration(timeout) * time.Second):
		// 超时,杀死进程
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		return nil, fmt.Errorf("command timed out after %d seconds", timeout)
	case err := <-done:
		// 命令完成
		duration := time.Since(startTime)
		
		result := map[string]interface{}{
			"command":  command,
			"duration": duration.String(),
			"stdout":   stdout.String(),
			"stderr":   stderr.String(),
		}
		
		if err != nil {
			result["error"] = err.Error()
			result["exit_code"] = cmd.ProcessState.ExitCode()
		} else {
			result["exit_code"] = 0
		}
		
		return result, nil
	}
}
