package tools

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FileReadTool reads file contents
type FileReadTool struct {
	BaseTool
}

// NewFileReadTool creates a new file read tool
func NewFileReadTool() *FileReadTool {
	return &FileReadTool{
		BaseTool: BaseTool{
			name:        "read",
			description: "Read the contents of a file from the local filesystem",
			parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"file_path": map[string]interface{}{
						"type":        "string",
						"description": "The absolute path to the file to read",
					},
					"offset": map[string]interface{}{
						"type":        "integer",
						"description": "The line number to start reading from",
					},
					"limit": map[string]interface{}{
						"type":        "integer",
						"description": "The number of lines to read",
					},
				},
				"required": []string{"file_path"},
			},
		},
	}
}

// Execute reads a file
func (t *FileReadTool) Execute(params map[string]interface{}) (interface{}, error) {
	filePath, err := GetStringParam(params, "file_path", true)
	if err != nil {
		return nil, err
	}
	
	// 检查是否是图片文件
	if isImageFile(filePath) {
		return t.readImageFile(filePath)
	}
	
	// 检查文件是否存在
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("file does not exist: %s", filePath)
	}
	
	// 检查是否是目录
	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory, not a file: %s", filePath)
	}
	
	// 读取文件
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()
	
	// 获取offset和limit
	offset, _ := GetIntParam(params, "offset", false)
	limit, _ := GetIntParam(params, "limit", false)
	
	// 如果没有指定offset和limit,读取整个文件
	if offset == 0 && limit == 0 {
		data, err := io.ReadAll(file)
		if err != nil {
			return nil, fmt.Errorf("failed to read file: %w", err)
		}
		return string(data), nil
	}
	
	// 否则按行读取
	lines := make([]string, 0)
	scanner := io.NewScanner(file)
	lineNum := 0
	
	for scanner.Scan() {
		lineNum++
		if lineNum < offset {
			continue
		}
		if limit > 0 && lineNum >= offset+limit {
			break
		}
		lines = append(lines, scanner.Text())
	}
	
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}
	
	return strings.Join(lines, "\n"), nil
}

// readImageFile reads an image file
func (t *FileReadTool) readImageFile(filePath string) (interface{}, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read image file: %w", err)
	}
	
	// 返回图片信息
	return map[string]interface{}{
		"type":     "image",
		"path":     filePath,
		"size":     len(data),
		"format":   strings.TrimPrefix(filepath.Ext(filePath), "."),
		"message":  fmt.Sprintf("Image file: %s (%d bytes)", filepath.Base(filePath), len(data)),
	}, nil
}

// isImageFile checks if file is an image
func isImageFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	imageExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg"}
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return true
		}
	}
	return false
}
