package kattie

import (
	"encoding/json"
	"time"

	"github.com/wirnat/kattie/types"
)

// Re-export types for backward compatibility
type (
	Role         = types.Role
	Message      = types.Message
	ToolCall     = types.ToolCall
	Function     = types.Function
	Messages     = types.Messages
	ChatOptions  = types.ChatOptions
	Tool         = types.Tool
	ToolFunction = types.ToolFunction
	LLMProvider  = types.LLMProvider
)

// Re-export constants
const (
	RoleUser      = types.RoleUser
	RoleAssistant = types.RoleAssistant
	RoleSystem    = types.RoleSystem
	RoleTool      = types.RoleTool
)

// MessagesToJSON converts messages to JSON string
func MessagesToJSON(m Messages) (string, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// MessagesFromJSON creates messages from JSON string
func MessagesFromJSON(jsonStr string) (Messages, error) {
	var messages Messages
	err := json.Unmarshal([]byte(jsonStr), &messages)
	return messages, err
}

// UserMessage is a convenience struct for user input
type UserMessage struct {
	Content  string                 `json:"content"`
	Username string                 `json:"username,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ToMessage converts UserMessage to Message
func (um UserMessage) ToMessage() Message {
	return Message{
		ID:        generateMessageID(),
		Role:      RoleUser,
		Content:   um.Content,
		Name:      um.Username,
		Metadata:  um.Metadata,
		Timestamp: time.Now(),
	}
}

// generateMessageID generates a unique ID for a message
func generateMessageID() string {
	return time.Now().Format("20060102150405") + "-" + generateRandomString(8)
}

// generateRandomString generates a random string of specified length
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
