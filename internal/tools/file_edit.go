package tools

import (
	"fmt"
	"os"
	"strings"
)

// FileEditTool edits a file by replacing text
type FileEditTool struct {
	BaseTool
}

// NewFileEditTool creates a new file edit tool
func NewFileEditTool() *FileEditTool {
	return &FileEditTool{
		BaseTool: BaseTool{
			name:        "edit",
			description: "Edit a file by replacing specific text",
			parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"file_path": map[string]interface{}{
						"type":        "string",
						"description": "The absolute path to the file to edit",
					},
					"old_string": map[string]interface{}{
						"type":        "string",
						"description": "The text to replace",
					},
					"new_string": map[string]interface{}{
						"type":        "string",
						"description": "The text to replace it with",
					},
				},
				"required": []string{"file_path", "old_string", "new_string"},
			},
		},
	}
}

// Execute edits a file
func (t *FileEditTool) Execute(params map[string]interface{}) (interface{}, error) {
	filePath, err := GetStringParam(params, "file_path", true)
	if err != nil {
		return nil, err
	}
	
	oldString, err := GetStringParam(params, "old_string", true)
	if err != nil {
		return nil, err
	}
	
	newString, err := GetStringParam(params, "new_string", true)
	if err != nil {
		return nil, err
	}
	
	// 读取文件
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	
	content := string(data)
	
	// 检查old_string是否存在
	if !strings.Contains(content, oldString) {
		return nil, fmt.Errorf("old_string not found in file")
	}
	
	// 检查是否唯一
	count := strings.Count(content, oldString)
	if count > 1 {
		return nil, fmt.Errorf("old_string appears %d times in file - must be unique", count)
	}
	
	// 替换文本
	newContent := strings.Replace(content, oldString, newString, 1)
	
	// 写回文件
	if err := os.WriteFile(filePath, []byte(newContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write file: %w", err)
	}
	
	return map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully edited %s", filePath),
	}, nil
}
