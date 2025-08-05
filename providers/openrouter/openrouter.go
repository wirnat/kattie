package openrouter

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
	DefaultBaseURL = "https://openrouter.ai/api/v1"
	DefaultModel   = "anthropic/claude-3.5-sonnet"
)

// Provider implements the Kattie LLMProvider interface for OpenRouter
type Provider struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
	timeout    time.Duration
	siteName   string
	siteURL    string
}

// Config holds configuration for OpenRouter provider
type Config struct {
	APIKey   string        `json:"api_key" yaml:"api_key"`
	BaseURL  string        `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	Model    string        `json:"model,omitempty" yaml:"model,omitempty"`
	Timeout  time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	SiteName string        `json:"site_name,omitempty" yaml:"site_name,omitempty"`
	SiteURL  string        `json:"site_url,omitempty" yaml:"site_url,omitempty"`
}

// NewProvider creates a new OpenRouter provider
func NewProvider(config Config) *Provider {
	if config.BaseURL == "" {
		config.BaseURL = DefaultBaseURL
	}
	if config.Model == "" {
		config.Model = DefaultModel
	}
	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second // OpenRouter might be slower due to routing
	}

	return &Provider{
		apiKey:   config.APIKey,
		baseURL:  config.BaseURL,
		model:    config.Model,
		timeout:  config.Timeout,
		siteName: config.SiteName,
		siteURL:  config.SiteURL,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
	}
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "openrouter"
}

// Chat sends messages to OpenRouter and returns response
func (p *Provider) Chat(ctx context.Context, messages types.Messages, options types.ChatOptions) (*types.Message, error) {
	// Convert Kattie messages to OpenRouter format (OpenAI-compatible)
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
		"stream":   options.Stream,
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

	// OpenRouter specific features
	if p.siteName != "" || p.siteURL != "" {
		transforms := make([]string, 0)
		requestBody["transforms"] = transforms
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

	// OpenRouter specific headers
	if p.siteName != "" {
		req.Header.Set("HTTP-Referer", p.siteURL)
		req.Header.Set("X-Title", p.siteName)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errorResp OpenRouterError
		if json.NewDecoder(resp.Body).Decode(&errorResp) == nil {
			return nil, fmt.Errorf("API request failed: %s", errorResp.Error.Message)
		}
		return nil, fmt.Errorf("API request failed with status %d", resp.StatusCode)
	}

	// Parse response
	var apiResponse OpenRouterResponse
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
		Metadata: map[string]interface{}{
			"model":         apiResponse.Model,
			"provider":      "openrouter",
			"finish_reason": choice.FinishReason,
		},
	}

	// Add usage information to metadata if available
	if apiResponse.Usage != nil {
		message.Metadata["usage"] = map[string]interface{}{
			"prompt_tokens":     apiResponse.Usage.PromptTokens,
			"completion_tokens": apiResponse.Usage.CompletionTokens,
			"total_tokens":      apiResponse.Usage.TotalTokens,
		}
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
	// More sophisticated estimation based on model type
	totalChars := 0
	for _, msg := range messages {
		totalChars += len(msg.Content)
		if msg.Name != "" {
			totalChars += len(msg.Name)
		}
		// Add tool call overhead
		for _, toolCall := range msg.ToolCalls {
			totalChars += len(toolCall.Function.Name) + len(toolCall.Function.Arguments)
		}
	}

	// Different models have different tokenization rates
	var tokensPerChar float64 = 0.25 // Default: ~4 chars per token

	// Adjust based on model family
	switch {
	case contains(p.model, "claude"):
		tokensPerChar = 0.24 // Claude is slightly more efficient
	case contains(p.model, "gpt"):
		tokensPerChar = 0.25 // Standard GPT tokenization
	case contains(p.model, "llama"):
		tokensPerChar = 0.26 // Llama models are slightly less efficient
	}

	tokens := int(float64(totalChars)*tokensPerChar) + (len(messages) * 4) // Message overhead
	return tokens, nil
}

// IsHealthy checks if the provider is healthy
func (p *Provider) IsHealthy(ctx context.Context) bool {
	// Health check with a very short timeout
	healthCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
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

// GetAvailableModels returns list of available models (if implemented by provider)
func (p *Provider) GetAvailableModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", p.baseURL+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	var modelsResp OpenRouterModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&modelsResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	models := make([]string, len(modelsResp.Data))
	for i, model := range modelsResp.Data {
		models[i] = model.ID
	}

	return models, nil
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			len(s) > len(substr)*2 && s[len(s)/2-len(substr)/2:len(s)/2+len(substr)/2] == substr)))
}

// OpenRouter API response structures
type OpenRouterResponse struct {
	ID      string             `json:"id"`
	Object  string             `json:"object"`
	Created int64              `json:"created"`
	Model   string             `json:"model"`
	Choices []OpenRouterChoice `json:"choices"`
	Usage   *OpenRouterUsage   `json:"usage,omitempty"`
}

type OpenRouterChoice struct {
	Index        int               `json:"index"`
	Message      OpenRouterMessage `json:"message"`
	FinishReason string            `json:"finish_reason"`
}

type OpenRouterMessage struct {
	Role      string               `json:"role"`
	Content   string               `json:"content"`
	ToolCalls []OpenRouterToolCall `json:"tool_calls,omitempty"`
}

type OpenRouterToolCall struct {
	ID       string             `json:"id"`
	Type     string             `json:"type"`
	Function OpenRouterFunction `json:"function"`
}

type OpenRouterFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type OpenRouterUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type OpenRouterError struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

type OpenRouterModelsResponse struct {
	Data []OpenRouterModel `json:"data"`
}

type OpenRouterModel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Pricing struct {
		Prompt     string `json:"prompt"`
		Completion string `json:"completion"`
	} `json:"pricing"`
}
