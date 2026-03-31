package tools

import (
	"encoding/json"
	"fmt"
)

// Tool represents an executable tool
type Tool interface {
	// Name returns the tool name
	Name() string
	
	// Description returns the tool description
	Description() string
	
	// Parameters returns the tool parameters schema
	Parameters() map[string]interface{}
	
	// Execute executes the tool with given parameters
	Execute(params map[string]interface{}) (interface{}, error)
}

// BaseTool provides common tool functionality
type BaseTool struct {
	name        string
	description string
	parameters  map[string]interface{}
}

// Name returns the tool name
func (t *BaseTool) Name() string {
	return t.name
}

// Description returns the tool description
func (t *BaseTool) Description() string {
	return t.description
}

// Parameters returns the tool parameters schema
func (t *BaseTool) Parameters() map[string]interface{} {
	return t.parameters
}

// ToolResult represents a tool execution result
type ToolResult struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ToJSON converts the result to JSON
func (r *ToolResult) ToJSON() string {
	data, _ := json.Marshal(r)
	return string(data)
}

// ErrorResult creates an error result
func ErrorResult(err error) *ToolResult {
	return &ToolResult{
		Success: false,
		Error:   err.Error(),
	}
}

// SuccessResult creates a success result
func SuccessResult(data interface{}) *ToolResult {
	return &ToolResult{
		Success: true,
		Data:    data,
	}
}

// GetStringParam gets a string parameter
func GetStringParam(params map[string]interface{}, key string, required bool) (string, error) {
	val, exists := params[key]
	if !exists {
		if required {
			return "", fmt.Errorf("required parameter '%s' not provided", key)
		}
		return "", nil
	}
	
	str, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("parameter '%s' must be a string", key)
	}
	
	return str, nil
}

// GetIntParam gets an integer parameter
func GetIntParam(params map[string]interface{}, key string, required bool) (int, error) {
	val, exists := params[key]
	if !exists {
		if required {
			return 0, fmt.Errorf("required parameter '%s' not provided", key)
		}
		return 0, nil
	}
	
	// JSON数字可能被解析为float64
	switch v := val.(type) {
	case int:
		return v, nil
	case float64:
		return int(v), nil
	case json.Number:
		return int(v), nil
	default:
		return 0, fmt.Errorf("parameter '%s' must be an integer", key)
	}
}

// GetBoolParam gets a boolean parameter
func GetBoolParam(params map[string]interface{}, key string, required bool) (bool, error) {
	val, exists := params[key]
	if !exists {
		if required {
			return false, fmt.Errorf("required parameter '%s' not provided", key)
		}
		return false, nil
	}
	
	b, ok := val.(bool)
	if !ok {
		return false, fmt.Errorf("parameter '%s' must be a boolean", key)
	}
	
	return b, nil
}

// GetArrayParam gets an array parameter
func GetArrayParam(params map[string]interface{}, key string, required bool) ([]interface{}, error) {
	val, exists := params[key]
	if !exists {
		if required {
			return nil, fmt.Errorf("required parameter '%s' not provided", key)
		}
		return nil, nil
	}
	
	arr, ok := val.([]interface{})
	if !ok {
		return nil, fmt.Errorf("parameter '%s' must be an array", key)
	}
	
	return arr, nil
}

// GetMapParam gets a map parameter
func GetMapParam(params map[string]interface{}, key string, required bool) (map[string]interface{}, error) {
	val, exists := params[key]
	if !exists {
		if required {
			return nil, fmt.Errorf("required parameter '%s' not provided", key)
		}
		return nil, nil
	}
	
	m, ok := val.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("parameter '%s' must be an object", key)
	}
	
	return m, nil
}
