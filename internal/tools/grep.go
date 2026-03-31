package tools

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// GrepTool searches for patterns in files
type GrepTool struct {
	BaseTool
}

// NewGrepTool creates a new grep tool
func NewGrepTool() *GrepTool {
	return &GrepTool{
		BaseTool: BaseTool{
			name:        "grep",
			description: "Search for a pattern in files",
			parameters: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"pattern": map[string]interface{}{
						"type":        "string",
						"description": "The pattern to search for",
					},
					"path": map[string]interface{}{
						"type":        "string",
						"description": "The path to search in",
					},
					"glob": map[string]interface{}{
						"type":        "string",
						"description": "Glob pattern to filter files",
					},
					"case_sensitive": map[string]interface{}{
						"type":        "boolean",
						"description": "Case sensitive search",
					},
					"recursive": map[string]interface{}{
						"type":        "boolean",
						"description": "Search recursively",
					},
				},
				"required": []string{"pattern"},
			},
		},
	}
}

// Execute searches for a pattern
func (t *GrepTool) Execute(params map[string]interface{}) (interface{}, error) {
	pattern, err := GetStringParam(params, "pattern", true)
	if err != nil {
		return nil, err
	}
	
	path, _ := GetStringParam(params, "path", false)
	if path == "" {
		path = "."
	}
	
	glob, _ := GetStringParam(params, "glob", false)
	caseSensitive, _ := GetBoolParam(params, "case_sensitive", false)
	recursive, _ := GetBoolParam(params, "recursive", false)
	if !recursive {
		recursive = true // 默认递归搜索
	}
	
	// 编译正则表达式
	var re *regexp.Regexp
	if caseSensitive {
		re, err = regexp.Compile(pattern)
	} else {
		re, err = regexp.Compile("(?i)" + pattern)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid pattern: %w", err)
	}
	
	// 搜索文件
	results := make([]map[string]interface{}, 0)
	
	err = filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		
		// 跳过目录
		if info.IsDir() {
			if !recursive && filePath != path {
				return filepath.SkipDir
			}
			return nil
		}
		
		// 检查glob模式
		if glob != "" {
			matched, err := filepath.Match(glob, filepath.Base(filePath))
			if err != nil || !matched {
				return nil
			}
		}
		
		// 搜索文件内容
		matches, err := t.searchFile(filePath, re)
		if err != nil {
			return nil
		}
		
		if len(matches) > 0 {
			results = append(results, map[string]interface{}{
				"file":    filePath,
				"matches": matches,
			})
		}
		
		return nil
	})
	
	if err != nil {
		return nil, fmt.Errorf("error searching files: %w", err)
	}
	
	return results, nil
}

// searchFile searches a file for matches
func (t *GrepTool) searchFile(filePath string, re *regexp.Regexp) ([]map[string]interface{}, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	matches := make([]map[string]interface{}, 0)
	scanner := bufio.NewScanner(file)
	lineNum := 0
	
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		
		if re.MatchString(line) {
			matches = append(matches, map[string]interface{}{
				"line_number": lineNum,
				"content":     strings.TrimSpace(line),
			})
		}
	}
	
	return matches, scanner.Err()
}
