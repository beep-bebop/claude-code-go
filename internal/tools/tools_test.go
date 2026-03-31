package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileReadTool_Execute(t *testing.T) {
	// Create temp file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	content := "Hello, World!\nLine 2\nLine 3"
	
	if err := os.WriteFile(testFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	
	tool := NewFileReadTool()
	
	tests := []struct {
		name    string
		params  map[string]interface{}
		wantErr bool
	}{
		{
			name: "read entire file",
			params: map[string]interface{}{
				"file_path": testFile,
			},
			wantErr: false,
		},
		{
			name: "read with offset",
			params: map[string]interface{}{
				"file_path": testFile,
				"offset":    2,
			},
			wantErr: false,
		},
		{
			name: "read with limit",
			params: map[string]interface{}{
				"file_path": testFile,
				"offset":    1,
				"limit":     1,
			},
			wantErr: false,
		},
		{
			name: "missing file_path",
			params: map[string]interface{}{
				"offset": 1,
			},
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tool.Execute(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("FileReadTool.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFileWriteTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	tool := NewFileWriteTool()
	
	tests := []struct {
		name    string
		params  map[string]interface{}
		wantErr bool
	}{
		{
			name: "write file",
			params: map[string]interface{}{
				"file_path": filepath.Join(tmpDir, "output.txt"),
				"content":   "Test content",
			},
			wantErr: false,
		},
		{
			name: "write to nested directory",
			params: map[string]interface{}{
				"file_path": filepath.Join(tmpDir, "sub", "dir", "output.txt"),
				"content":   "Nested content",
			},
			wantErr: false,
		},
		{
			name: "missing content",
			params: map[string]interface{}{
				"file_path": filepath.Join(tmpDir, "output.txt"),
			},
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tool.Execute(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("FileWriteTool.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFileEditTool_Execute(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "edit.txt")
	originalContent := "Hello World\nThis is a test\nGoodbye World"
	
	if err := os.WriteFile(testFile, []byte(originalContent), 0644); err != nil {
		t.Fatal(err)
	}
	
	tool := NewFileEditTool()
	
	tests := []struct {
		name    string
		params  map[string]interface{}
		wantErr bool
	}{
		{
			name: "simple edit",
			params: map[string]interface{}{
				"file_path":   testFile,
				"old_string":  "Hello World",
				"new_string":  "Hi there",
			},
			wantErr: false,
		},
		{
			name: "non-existent old string",
			params: map[string]interface{}{
				"file_path":   testFile,
				"old_string":  "Does not exist",
				"new_string":  "Replacement",
			},
			wantErr: true,
		},
		{
			name: "missing old_string",
			params: map[string]interface{}{
				"file_path":  testFile,
				"new_string": "Something",
			},
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tool.Execute(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("FileEditTool.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestBashTool_Execute(t *testing.T) {
	tool := NewBashTool()
	
	tests := []struct {
		name    string
		params  map[string]interface{}
		wantErr bool
	}{
		{
			name: "echo command",
			params: map[string]interface{}{
				"command": "echo 'Hello'",
			},
			wantErr: false,
		},
		{
			name: "list files",
			params: map[string]interface{}{
				"command": "ls",
			},
			wantErr: false,
		},
		{
			name: "missing command",
			params: map[string]interface{}{
				"timeout": 10,
			},
			wantErr: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tool.Execute(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("BashTool.Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
