package kattie

import (
	"time"
)

// ProviderConfig holds configuration for a specific provider
type ProviderConfig struct {
	Name     string                 `json:"name" yaml:"name"`
	Priority int                    `json:"priority" yaml:"priority"`
	APIKey   string                 `json:"api_key" yaml:"api_key"`
	Model    string                 `json:"model" yaml:"model"`
	BaseURL  string                 `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	Config   map[string]interface{} `json:"config,omitempty" yaml:"config,omitempty"`
	Timeout  time.Duration          `json:"timeout" yaml:"timeout"`
}

// Usage represents token usage information
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

// ChatResponse represents the response from a chat request
type ChatResponse struct {
	Message *Message `json:"message"`
	Usage   *Usage   `json:"usage,omitempty"`
}

// ProviderManager manages multiple LLM providers
type ProviderManager struct {
	providers map[string]LLMProvider
	configs   map[string]ProviderConfig
}

// NewProviderManager creates a new provider manager
func NewProviderManager() *ProviderManager {
	return &ProviderManager{
		providers: make(map[string]LLMProvider),
		configs:   make(map[string]ProviderConfig),
	}
}

// RegisterProvider registers a new provider
func (pm *ProviderManager) RegisterProvider(provider LLMProvider, config ProviderConfig) {
	pm.providers[provider.Name()] = provider
	pm.configs[provider.Name()] = config
}

// GetProvider returns a provider by name
func (pm *ProviderManager) GetProvider(name string) (LLMProvider, bool) {
	provider, exists := pm.providers[name]
	return provider, exists
}

// GetProvidersByPriority returns providers sorted by priority
func (pm *ProviderManager) GetProvidersByPriority() []LLMProvider {
	type providerWithPriority struct {
		provider LLMProvider
		priority int
	}

	var providers []providerWithPriority
	for name, provider := range pm.providers {
		config := pm.configs[name]
		providers = append(providers, providerWithPriority{
			provider: provider,
			priority: config.Priority,
		})
	}

	// Sort by priority (lower number = higher priority)
	for i := 0; i < len(providers)-1; i++ {
		for j := i + 1; j < len(providers); j++ {
			if providers[i].priority > providers[j].priority {
				providers[i], providers[j] = providers[j], providers[i]
			}
		}
	}

	result := make([]LLMProvider, len(providers))
	for i, p := range providers {
		result[i] = p.provider
	}

	return result
}

// ListProviders returns all registered provider names
func (pm *ProviderManager) ListProviders() []string {
	names := make([]string, 0, len(pm.providers))
	for name := range pm.providers {
		names = append(names, name)
	}
	return names
}
