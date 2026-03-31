package tools

import (
	"fmt"
	"os"
	"path/filepath"
)

// FileWriteTool writes content to a file
type FileWriteTool struct {
	BaseTool
}

// NewFileWriteTool creates a new file write tool
func NewFileWriteTool() *FileWriteTool {
	return &FileWriteTool{
		BaseTool: BaseTool{
			name:        "write",
			description: "Write content to a file on the local filesystem",
			parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"file_path": map[string]interface{}{
						"type":        "string",
						"description": "The absolute path to the file to write",
					},
					"content": map[string]interface{}{
						"type":        "string",
						"description": "The content to write to the file",
					},
				},
				"required": []string{"file_path", "content"},
			},
		},
	}
}

// Execute writes to a file
func (t *FileWriteTool) Execute(params map[string]interface{}) (interface{}, error) {
	filePath, err := GetStringParam(params, "file_path", true)
	if err != nil {
		return nil, err
	}
	
	content, err := GetStringParam(params, "content", true)
	if err != nil {
		return nil, err
	}
	
	// 确保目录存在
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}
	
	// 写入文件
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}
	
	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully wrote to %s", filePath),
		"size":    len(content),
	}, nil
}
