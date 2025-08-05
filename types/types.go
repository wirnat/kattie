package types

import (
	"context"
	"time"
)

// Role represents the role of a message
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleSystem    Role = "system"
	RoleTool      Role = "tool"
)

// Message represents a single message in a conversation
type Message struct {
	ID         string                 `json:"id"`
	Role       Role                   `json:"role"`
	Content    string                 `json:"content"`
	Name       string                 `json:"name,omitempty"`
	ToolCalls  []ToolCall             `json:"tool_calls,omitempty"`
	ToolCallID string                 `json:"tool_call_id,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
}

// ToolCall represents a tool call made by the LLM
type ToolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function represents a function call within a tool call
type Function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Messages represents a slice of messages
type Messages []Message

// Add adds one or more messages to the slice
func (m *Messages) Add(messages ...Message) {
	*m = append(*m, messages...)
}

// GetLastMessage returns the last message in the slice
func (m Messages) GetLastMessage() *Message {
	if len(m) == 0 {
		return nil
	}
	return &m[len(m)-1]
}

// FilterByRole returns messages with the specified role
func (m Messages) FilterByRole(role Role) Messages {
	var filtered Messages
	for _, msg := range m {
		if msg.Role == role {
			filtered = append(filtered, msg)
		}
	}
	return filtered
}

// ChatOptions holds options for chat requests
type ChatOptions struct {
	Temperature float32 `json:"temperature,omitempty"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
	TopP        float32 `json:"top_p,omitempty"`
	Stream      bool    `json:"stream,omitempty"`
	Tools       []Tool  `json:"tools,omitempty"`
	ToolChoice  string  `json:"tool_choice,omitempty"`
}

// Tool represents a tool/function that can be called by the LLM
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction represents a function definition for tools
type ToolFunction struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

// LLMProvider interface defines the contract for LLM providers
type LLMProvider interface {
	// Name returns the provider name
	Name() string

	// Chat sends messages to the LLM and returns response
	Chat(ctx context.Context, messages Messages, options ChatOptions) (*Message, error)

	// CountTokens counts tokens in the given messages
	CountTokens(messages Messages) (int, error)

	// IsHealthy checks if the provider is healthy
	IsHealthy(ctx context.Context) bool
}
