package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/wirnat/kattie/types"
)

// Compile-time check to ensure Provider implements LLMProvider interface
var _ types.LLMProvider = (*Provider)(nil)

const (
	DefaultBaseURL = "https://api.deepseek.com/v1"
	DefaultModel   = "deepseek-chat"
)

// Provider implements the Kattie LLMProvider interface for DeepSeek
type Provider struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
	timeout    time.Duration
}

// Config holds configuration for DeepSeek provider
type Config struct {
	APIKey  string        `json:"api_key" yaml:"api_key"`
	BaseURL string        `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	Model   string        `json:"model,omitempty" yaml:"model,omitempty"`
	Timeout time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`
}

// NewProvider creates a new DeepSeek provider
func NewProvider(config Config) *Provider {
	if config.BaseURL == "" {
		config.BaseURL = DefaultBaseURL
	}
	if config.Model == "" {
		config.Model = DefaultModel
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	return &Provider{
		apiKey:  config.APIKey,
		baseURL: config.BaseURL,
		model:   config.Model,
		timeout: config.Timeout,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "deepseek"
}

// Chat sends messages to DeepSeek and returns response
func (p *Provider) Chat(ctx context.Context, messages types.Messages, options types.ChatOptions) (*types.Message, error) {
	// Convert Kattie messages to DeepSeek format
	apiMessages := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		apiMessages[i] = map[string]interface{}{
			"role":    string(msg.Role),
			"content": msg.Content,
		}
		if msg.Name != "" {
			apiMessages[i]["name"] = msg.Name
		}
		if len(msg.ToolCalls) > 0 {
			apiMessages[i]["tool_calls"] = msg.ToolCalls
		}
		if msg.ToolCallID != "" {
			apiMessages[i]["tool_call_id"] = msg.ToolCallID
		}
	}

	// Prepare request body
	requestBody := map[string]interface{}{
		"model":    p.model,
		"messages": apiMessages,
		"stream":   false,
	}

	// Apply options
	if options.Temperature > 0 {
		requestBody["temperature"] = options.Temperature
	}
	if options.MaxTokens > 0 {
		requestBody["max_tokens"] = options.MaxTokens
	}
	if options.TopP > 0 {
		requestBody["top_p"] = options.TopP
	}
	if len(options.Tools) > 0 {
		requestBody["tools"] = options.Tools
		if options.ToolChoice != "" {
			requestBody["tool_choice"] = options.ToolChoice
		}
	}

	// Make HTTP request
	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	// Parse response
	var apiResponse DeepSeekResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(apiResponse.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	choice := apiResponse.Choices[0]
	message := &types.Message{
		ID:        apiResponse.ID,
		Role:      types.Role(choice.Message.Role),
		Content:   choice.Message.Content,
		Timestamp: time.Now(),
	}

	// Handle tool calls if present
	if len(choice.Message.ToolCalls) > 0 {
		toolCalls := make([]types.ToolCall, len(choice.Message.ToolCalls))
		for i, tc := range choice.Message.ToolCalls {
			toolCalls[i] = types.ToolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: types.Function{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			}
		}
		message.ToolCalls = toolCalls
	}

	return message, nil
}

// CountTokens estimates token count for messages
func (p *Provider) CountTokens(messages types.Messages) (int, error) {
	// Simple estimation: ~4 characters per token
	totalChars := 0
	for _, msg := range messages {
		totalChars += len(msg.Content)
		if msg.Name != "" {
			totalChars += len(msg.Name)
		}
	}

	// Add some overhead for message structure
	tokens := (totalChars / 4) + (len(messages) * 5)
	return tokens, nil
}

// IsHealthy checks if the provider is healthy
func (p *Provider) IsHealthy(ctx context.Context) bool {
	// Simple health check - try to make a minimal request
	healthCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	messages := types.Messages{
		{
			Role:    types.RoleUser,
			Content: "ping",
		},
	}

	_, err := p.Chat(healthCtx, messages, types.ChatOptions{
		MaxTokens: 1,
	})

	return err == nil
}

// DeepSeek API response structures
type DeepSeekResponse struct {
	ID      string           `json:"id"`
	Object  string           `json:"object"`
	Created int64            `json:"created"`
	Model   string           `json:"model"`
	Choices []DeepSeekChoice `json:"choices"`
	Usage   DeepSeekUsage    `json:"usage"`
}

type DeepSeekChoice struct {
	Index        int             `json:"index"`
	Message      DeepSeekMessage `json:"message"`
	FinishReason string          `json:"finish_reason"`
}

type DeepSeekMessage struct {
	Role      string             `json:"role"`
	Content   string             `json:"content"`
	ToolCalls []DeepSeekToolCall `json:"tool_calls,omitempty"`
}

type DeepSeekToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function DeepSeekFunction `json:"function"`
}

type DeepSeekFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type DeepSeekUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}
