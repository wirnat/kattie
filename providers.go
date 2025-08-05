package kattie

import (
	"context"
	"fmt"
	"time"

	"github.com/wirnat/kattie/providers/deepseek"
	"github.com/wirnat/kattie/providers/openrouter"
)

// ProviderType represents the type of LLM provider
type ProviderType string

const (
	ProviderTypeDeepSeek   ProviderType = "deepseek"
	ProviderTypeOpenRouter ProviderType = "openrouter"
)

// QuickProviderConfig provides a simplified way to configure common providers
type QuickProviderConfig struct {
	Type     ProviderType  `json:"type" yaml:"type"`
	APIKey   string        `json:"api_key" yaml:"api_key"`
	Model    string        `json:"model,omitempty" yaml:"model,omitempty"`
	Priority int           `json:"priority" yaml:"priority"`
	Timeout  time.Duration `json:"timeout,omitempty" yaml:"timeout,omitempty"`

	// OpenRouter specific
	SiteName string `json:"site_name,omitempty" yaml:"site_name,omitempty"`
	SiteURL  string `json:"site_url,omitempty" yaml:"site_url,omitempty"`
}

// AddQuickProvider adds a provider using simplified configuration
func (k *Kattie) AddQuickProvider(config QuickProviderConfig) error {
	switch config.Type {
	case ProviderTypeDeepSeek:
		return k.addDeepSeekProvider(config)
	case ProviderTypeOpenRouter:
		return k.addOpenRouterProvider(config)
	default:
		return fmt.Errorf("unsupported provider type: %s", config.Type)
	}
}

// AddQuickProviders adds multiple providers using simplified configuration
func (k *Kattie) AddQuickProviders(configs []QuickProviderConfig) error {
	for _, config := range configs {
		if err := k.AddQuickProvider(config); err != nil {
			return fmt.Errorf("failed to add provider %s: %w", config.Type, err)
		}
	}
	return nil
}

func (k *Kattie) addDeepSeekProvider(config QuickProviderConfig) error {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	provider := deepseek.NewProvider(deepseek.Config{
		APIKey:  config.APIKey,
		Model:   config.Model,
		Timeout: config.Timeout,
	})

	providerConfig := ProviderConfig{
		Name:     string(config.Type),
		Priority: config.Priority,
		Model:    config.Model,
		Timeout:  config.Timeout,
	}

	k.RegisterProvider(provider, providerConfig)
	return nil
}

func (k *Kattie) addOpenRouterProvider(config QuickProviderConfig) error {
	if config.Timeout == 0 {
		config.Timeout = 60 * time.Second
	}
	if config.Model == "" {
		config.Model = "anthropic/claude-3.5-sonnet"
	}

	provider := openrouter.NewProvider(openrouter.Config{
		APIKey:   config.APIKey,
		Model:    config.Model,
		Timeout:  config.Timeout,
		SiteName: config.SiteName,
		SiteURL:  config.SiteURL,
	})

	providerConfig := ProviderConfig{
		Name:     string(config.Type),
		Priority: config.Priority,
		Model:    config.Model,
		Timeout:  config.Timeout,
	}

	k.RegisterProvider(provider, providerConfig)
	return nil
}

// Preset configurations for common setups
var (
	// DeepSeekPreset provides a preset configuration for DeepSeek
	DeepSeekPreset = QuickProviderConfig{
		Type:     ProviderTypeDeepSeek,
		Model:    "deepseek-chat",
		Priority: 1,
		Timeout:  30 * time.Second,
	}

	// OpenRouterClaudePreset provides a preset configuration for OpenRouter with Claude
	OpenRouterClaudePreset = QuickProviderConfig{
		Type:     ProviderTypeOpenRouter,
		Model:    "anthropic/claude-3.5-sonnet",
		Priority: 2,
		Timeout:  60 * time.Second,
	}

	// OpenRouterGPT4Preset provides a preset configuration for OpenRouter with GPT-4
	OpenRouterGPT4Preset = QuickProviderConfig{
		Type:     ProviderTypeOpenRouter,
		Model:    "openai/gpt-4-turbo",
		Priority: 2,
		Timeout:  45 * time.Second,
	}
)

// NewWithProviders creates a new Kattie instance with quick provider setup
func NewWithProviders(config Config, apiKeys map[ProviderType]string) (*Kattie, error) {
	k, err := New(config)
	if err != nil {
		return nil, err
	}

	var providerConfigs []QuickProviderConfig

	// Add DeepSeek if API key provided
	if apiKey, exists := apiKeys[ProviderTypeDeepSeek]; exists && apiKey != "" {
		deepseekConfig := DeepSeekPreset
		deepseekConfig.APIKey = apiKey
		providerConfigs = append(providerConfigs, deepseekConfig)
	}

	// Add OpenRouter if API key provided
	if apiKey, exists := apiKeys[ProviderTypeOpenRouter]; exists && apiKey != "" {
		openrouterConfig := OpenRouterClaudePreset
		openrouterConfig.APIKey = apiKey
		// Adjust priority if DeepSeek is not available
		if _, hasDeepSeek := apiKeys[ProviderTypeDeepSeek]; !hasDeepSeek || apiKeys[ProviderTypeDeepSeek] == "" {
			openrouterConfig.Priority = 1
		}
		providerConfigs = append(providerConfigs, openrouterConfig)
	}

	if len(providerConfigs) == 0 {
		k.logger.Warn("No providers configured - make sure to add providers before using Chat()")
		return k, nil
	}

	if err := k.AddQuickProviders(providerConfigs); err != nil {
		return nil, fmt.Errorf("failed to configure providers: %w", err)
	}

	return k, nil
}

// GetProviderStats returns statistics about registered providers
func (k *Kattie) GetProviderStats() map[string]ProviderStats {
	stats := make(map[string]ProviderStats)

	for _, name := range k.ListProviders() {
		provider, exists := k.GetProvider(name)
		if !exists {
			continue
		}

		// Basic health check
		ctx := context.Background()
		isHealthy := provider.IsHealthy(ctx)

		stats[name] = ProviderStats{
			Name:      name,
			IsHealthy: isHealthy,
		}
	}

	return stats
}

// ProviderStats holds statistics about a provider
type ProviderStats struct {
	Name      string `json:"name"`
	IsHealthy bool   `json:"is_healthy"`
	// More stats can be added here in the future:
	// RequestCount  int     `json:"request_count"`
	// SuccessRate   float64 `json:"success_rate"`
	// AvgResponse   time.Duration `json:"avg_response_time"`
}
