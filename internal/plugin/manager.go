package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Plugin represents a Claude Code plugin
type Plugin struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Version     string                 `json:"version"`
	Description string                 `json:"description"`
	Author      string                 `json:"author"`
	Enabled     bool                   `json:"enabled"`
	Path        string                 `json:"path"`
	Config      map[string]interface{} `json:"config,omitempty"`
	Hooks       []Hook                 `json:"hooks,omitempty"`
	Skills      []Skill                `json:"skills,omitempty"`
}

// Hook represents a plugin hook
type Hook struct {
	Name        string `json:"name"`
	Type        string `json:"type"` // PreToolUse, PostToolUse, PreMessage, PostMessage
	Description string `json:"description"`
	Handler     string `json:"handler"` // Function name to call
}

// Skill represents a plugin skill
type Skill struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Trigger     string `json:"trigger"` // Pattern or command to trigger
	Handler     string `json:"handler"`
}

// Manager manages plugins
type Manager struct {
	plugins map[string]*Plugin
	mu      sync.RWMutex
}

// NewManager creates a new plugin manager
func NewManager() *Manager {
	return &Manager{
		plugins: make(map[string]*Plugin),
	}
}

// Load loads all plugins from the plugins directory
func (m *Manager) Load() error {
	pluginDir := filepath.Join(os.Getenv("HOME"), ".claude", "plugins")
	
	if _, err := os.Stat(pluginDir); os.IsNotExist(err) {
		return nil // No plugins directory
	}
	
	// Load each plugin
	entries, err := os.ReadDir(pluginDir)
	if err != nil {
		return fmt.Errorf("failed to read plugins directory: %w", err)
	}
	
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		
		pluginPath := filepath.Join(pluginDir, entry.Name())
		if err := m.loadPlugin(pluginPath); err != nil {
			fmt.Printf("Warning: failed to load plugin %s: %v\n", entry.Name(), err)
			continue
		}
	}
	
	return nil
}

// loadPlugin loads a single plugin
func (m *Manager) loadPlugin(path string) error {
	manifestPath := filepath.Join(path, "plugin.json")
	
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("failed to read plugin manifest: %w", err)
	}
	
	var plugin Plugin
	if err := json.Unmarshal(data, &plugin); err != nil {
		return fmt.Errorf("failed to parse plugin manifest: %w", err)
	}
	
	plugin.Path = path
	
	m.mu.Lock()
	m.plugins[plugin.ID] = &plugin
	m.mu.Unlock()
	
	return nil
}

// Get retrieves a plugin by ID
func (m *Manager) Get(id string) *Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.plugins[id]
}

// List returns all loaded plugins
func (m *Manager) List() []*Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	plugins := make([]*Plugin, 0, len(m.plugins))
	for _, plugin := range m.plugins {
		plugins = append(plugins, plugin)
	}
	
	return plugins
}

// Enable enables a plugin
func (m *Manager) Enable(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return fmt.Errorf("plugin %s not found", id)
	}
	
	plugin.Enabled = true
	return m.savePlugin(plugin)
}

// Disable disables a plugin
func (m *Manager) Disable(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	plugin, exists := m.plugins[id]
	if !exists {
		return fmt.Errorf("plugin %s not found", id)
	}
	
	plugin.Enabled = false
	return m.savePlugin(plugin)
}

// savePlugin saves a plugin's configuration
func (m *Manager) savePlugin(plugin *Plugin) error {
	manifestPath := filepath.Join(plugin.Path, "plugin.json")
	
	data, err := json.MarshalIndent(plugin, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal plugin: %w", err)
	}
	
	if err := os.WriteFile(manifestPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write plugin manifest: %w", err)
	}
	
	return nil
}

// GetHooks returns all hooks for a given type
func (m *Manager) GetHooks(hookType string) []Hook {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	hooks := make([]Hook, 0)
	for _, plugin := range m.plugins {
		if !plugin.Enabled {
			continue
		}
		for _, hook := range plugin.Hooks {
			if hook.Type == hookType {
				hooks = append(hooks, hook)
			}
		}
	}
	
	return hooks
}

// GetSkills returns all available skills
func (m *Manager) GetSkills() []Skill {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	skills := make([]Skill, 0)
	for _, plugin := range m.plugins {
		if !plugin.Enabled {
			continue
		}
		skills = append(skills, plugin.Skills...)
	}
	
	return skills
}

// Install installs a plugin from a path or URL
func (m *Manager) Install(source string) error {
	// TODO: Implement plugin installation
	return fmt.Errorf("plugin installation not yet implemented")
}

// Uninstall removes a plugin
func (m *Manager) Uninstall(id string) error {
	plugin := m.Get(id)
	if plugin == nil {
		return fmt.Errorf("plugin %s not found", id)
	}
	
	// Remove plugin directory
	if err := os.RemoveAll(plugin.Path); err != nil {
		return fmt.Errorf("failed to remove plugin directory: %w", err)
	}
	
	// Remove from memory
	m.mu.Lock()
	delete(m.plugins, id)
	m.mu.Unlock()
	
	return nil
}
