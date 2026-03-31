package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// UI represents the terminal UI
type UI struct {
	coordinator Coordinator
	textInput   textinput.Model
	messages    []string
	ready       bool
	err         error
}

// Coordinator interface for UI
type Coordinator interface {
	ExecuteQuery(query string) (string, error)
	GetMessageChan() <-chan interface{}
}

// NewUI creates a new UI
func NewUI(coordinator Coordinator) *UI {
	ti := textinput.New()
	ti.Placeholder = "Ask Claude..."
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 80

	return &UI{
		coordinator: coordinator,
		textInput:   ti,
		messages:    make([]string, 0),
		err:         nil,
	}
}

// Start starts the UI
func (u *UI) Start() error {
	p := tea.NewProgram(u, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

// Init initializes the UI
func (u *UI) Init() tea.Cmd {
	return textinput.Blink
}

// Update updates the UI
func (u *UI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			// 发送消息
			query := u.textInput.Value()
			if query != "" {
				u.messages = append(u.messages, fmt.Sprintf("You: %s", query))
				
				// 执行查询
				response, err := u.coordinator.ExecuteQuery(query)
				if err != nil {
					u.messages = append(u.messages, fmt.Sprintf("Error: %v", err))
				} else {
					u.messages = append(u.messages, fmt.Sprintf("Claude: %s", response))
				}
				
				u.textInput.SetValue("")
			}
			return u, nil
			
		case tea.KeyCtrlC, tea.KeyEsc:
			return u, tea.Quit
		}

	case error:
		u.err = msg
		return u, nil
	}

	// 更新文本输入
	var cmd tea.Cmd
	u.textInput, cmd = u.textInput.Update(msg)
	cmds = append(cmds, cmd)

	return u, tea.Batch(cmds...)
}

// View renders the UI
func (u *UI) View() string {
	// 样式定义
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7C3AED")).
		Padding(1, 2)

	messageStyle := lipgloss.NewStyle().
		Padding(0, 2)

	inputStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#10B981")).
		Padding(1, 2)

	// 构建UI
	var b strings.Builder

	// 标题
	b.WriteString(titleStyle.Render("🤖 Claude Code - AI Coding Assistant"))
	b.WriteString("\n\n")

	// 消息历史
	if len(u.messages) > 0 {
		maxMessages := 20
		start := 0
		if len(u.messages) > maxMessages {
			start = len(u.messages) - maxMessages
		}
		
		for i := start; i < len(u.messages); i++ {
			b.WriteString(messageStyle.Render(u.messages[i]))
			b.WriteString("\n")
		}
	} else {
		b.WriteString(messageStyle.Render("Welcome to Claude Code! Start typing to ask a question."))
		b.WriteString("\n")
	}

	b.WriteString("\n")

	// 输入框
	b.WriteString(inputStyle.Render("> " + u.textInput.View()))
	b.WriteString("\n\n")

	// 帮助信息
	helpStyle := lipgloss.NewStyle().Faint(true)
	b.WriteString(helpStyle.Render("Enter: Send | Ctrl+C: Exit"))

	return b.String()
}

// AddMessage adds a message to the UI
func (u *UI) AddMessage(msg string) {
	u.messages = append(u.messages, msg)
}

// ClearMessages clears all messages
func (u *UI) ClearMessages() {
	u.messages = make([]string, 0)
}
