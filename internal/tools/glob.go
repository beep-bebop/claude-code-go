package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// GlobTool finds files matching a pattern
type GlobTool struct {
	BaseTool
}

// NewGlobTool creates a new glob tool
func NewGlobTool() *GlobTool {
	return &GlobTool{
		BaseTool: BaseTool{
			name:        "glob",
			description: "Find files matching a pattern",
			parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"pattern": map[string]interface{}{
						"type":        "string",
						"description": "The glob pattern to match",
					},
					"path": map[string]interface{}{
						"type":        "string",
						"description": "The directory to search in",
					},
				},
				"required": []string{"pattern"},
			},
		},
	}
}

// Execute finds files matching a pattern
func (t *GlobTool) Execute(params map[string]interface{}) (interface{}, error) {
	pattern, err := GetStringParam(params, "pattern", true)
	if err != nil {
		return nil, err
	}
	
	path, _ := GetStringParam(params, "path", false)
	if path == "" {
		path = "."
	}
	
	// 规范化路径
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}
	
	// 搜索文件
	matches := make([]string, 0)
	
	err = filepath.Walk(absPath, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		
		// 跳过目录
		if info.IsDir() {
			return nil
		}
		
		// 检查是否匹配模式
		relPath, err := filepath.Rel(absPath, filePath)
		if err != nil {
			return nil
		}
		
		// 支持多个模式
		patterns := strings.Split(pattern, ",")
		for _, p := range patterns {
			p = strings.TrimSpace(p)
			matched, err := filepath.Match(p, filepath.Base(filePath))
			if err != nil {
				continue
			}
			if matched {
				matches = append(matches, filePath)
				break
			}
			
			// 也尝试匹配相对路径
			matched, err = filepath.Match(p, relPath)
			if err != nil {
				continue
			}
			if matched {
				matches = append(matches, filePath)
				break
			}
		}
		
		return nil
	})
	
	if err != nil {
		return nil, fmt.Errorf("error searching files: %w", err)
	}
	
	return map[string]interface{}{
		"pattern": pattern,
		"path":    absPath,
		"matches": matches,
		"count":   len(matches),
	}, nil
}
