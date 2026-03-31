package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ValidateAPIKey validates an API key format
func ValidateAPIKey(apiKey string) error {
	if apiKey == "" {
		return fmt.Errorf("API key cannot be empty")
	}
	
	// Claude API keys通常以sk-ant-开头
	if !strings.HasPrefix(apiKey, "sk-ant-") {
		return fmt.Errorf("invalid API key format - should start with 'sk-ant-'")
	}
	
	if len(apiKey) < 20 {
		return fmt.Errorf("API key too short")
	}
	
	return nil
}

// ExpandPath expands ~ to home directory
func ExpandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

// FileExists checks if a file exists
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// DirExists checks if a directory exists
func DirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// EnsureDir ensures a directory exists
func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// IsTextFile checks if a file is a text file
func IsTextFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	textExts := []string{
		".txt", ".md", ".json", ".yaml", ".yml", ".xml", ".html", ".css",
		".js", ".ts", ".jsx", ".tsx", ".py", ".java", ".go", ".rs", ".c", ".cpp",
		".h", ".hpp", ".sh", ".bash", ".zsh", ".fish", ".ps1", ".bat",
		".toml", ".ini", ".conf", ".cfg", ".env", ".gitignore", ".dockerignore",
		".sql", ".vue", ".svelte", ".rb", ".php", ".swift", ".kt", ".scala",
	}
	
	for _, textExt := range textExts {
		if ext == textExt {
			return true
		}
	}
	
	// 检查文件名
	filename := strings.ToLower(filepath.Base(path))
	specialFiles := []string{
		"makefile", "dockerfile", "jenkinsfile", "vagrantfile",
		"license", "readme", "changelog", "authors", "contributors",
	}
	
	for _, special := range specialFiles {
		if filename == special || strings.HasPrefix(filename, special+".") {
			return true
		}
	}
	
	return false
}

// IsBinaryFile checks if a file is binary
func IsBinaryFile(path string) bool {
	return !IsTextFile(path)
}

// SanitizeFilename sanitizes a filename
func SanitizeFilename(filename string) string {
	// 移除不允许的字符
	reg := regexp.MustCompile(`[<>:"/\\|?*]`)
	sanitized := reg.ReplaceAllString(filename, "_")
	
	// 移除首尾空格和点
	sanitized = strings.Trim(sanitized, " .")
	
	// 如果为空,使用默认名称
	if sanitized == "" {
		sanitized = "unnamed"
	}
	
	return sanitized
}

// GetFileExtension returns the file extension without the dot
func GetFileExtension(path string) string {
	ext := filepath.Ext(path)
	if ext == "" {
		return ""
	}
	return strings.TrimPrefix(ext, ".")
}

// GetFileLanguage returns the programming language based on file extension
func GetFileLanguage(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	
	languageMap := map[string]string{
		".go":   "Go",
		".js":   "JavaScript",
		".ts":   "TypeScript",
		".jsx":  "JavaScript React",
		".tsx":  "TypeScript React",
		".py":   "Python",
		".java": "Java",
		".rs":   "Rust",
		".c":    "C",
		".cpp":  "C++",
		".h":    "C Header",
		".hpp":  "C++ Header",
		".cs":   "C#",
		".rb":   "Ruby",
		".php":  "PHP",
		".swift": "Swift",
		".kt":   "Kotlin",
		".scala": "Scala",
		".vue":  "Vue",
		".svelte": "Svelte",
		".html": "HTML",
		".css":  "CSS",
		".scss": "SCSS",
		".less": "Less",
		".json": "JSON",
		".yaml": "YAML",
		".yml":  "YAML",
		".xml":  "XML",
		".md":   "Markdown",
		".sql":  "SQL",
		".sh":   "Shell",
		".bash": "Bash",
		".zsh":  "Zsh",
		".ps1":  "PowerShell",
	}
	
	if lang, ok := languageMap[ext]; ok {
		return lang
	}
	
	return "Plain Text"
}

// TruncateString truncates a string to a maximum length
func TruncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// SplitLines splits a string into lines
func SplitLines(s string) []string {
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// JoinLines joins lines into a string
func JoinLines(lines []string) string {
	return strings.Join(lines, "\n")
}
