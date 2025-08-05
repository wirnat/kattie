# Kattie Supported Providers

This document covers all supported LLM providers and how to use them with Kattie.

## 🚀 Quick Setup

### Method 1: One-liner Setup (Recommended)

```go
import "github.com/wirnat/kattie"

// Set your API keys
apiKeys := map[kattie.ProviderType]string{
    kattie.ProviderTypeDeepSeek:   "sk-your-deepseek-key",
    kattie.ProviderTypeOpenRouter: "sk-or-your-openrouter-key",
}

// One-liner setup with automatic provider configuration!
k, err := kattie.NewWithProviders(kattie.Config{
    Redis: kattie.RedisConfig{Address: "localhost:6379"},
    Session: kattie.SessionConfig{TTL: 1 * time.Hour},
}, apiKeys)

// That's it! Automatic fallback: DeepSeek → OpenRouter
```

### Method 2: Configuration-based Setup

```go
k, err := kattie.New(kattie.Config{...})

// Add providers with custom configuration
providerConfigs := []kattie.QuickProviderConfig{
    {
        Type:     kattie.ProviderTypeDeepSeek,
        APIKey:   "sk-your-deepseek-key",
        Priority: 1,
        Timeout:  30 * time.Second,
    },
    {
        Type:     kattie.ProviderTypeOpenRouter,
        APIKey:   "sk-or-your-openrouter-key", 
        Model:    "anthropic/claude-3.5-sonnet",
        Priority: 2,
        Timeout:  60 * time.Second,
        SiteName: "My App",
        SiteURL:  "https://myapp.com",
    },
}

k.AddQuickProviders(providerConfigs)
```

## 📋 Supported Providers

### 1. DeepSeek

**Best for**: Fast, cost-effective responses with good reasoning capabilities.

```go
// Quick setup
config := kattie.DeepSeekPreset
config.APIKey = "sk-your-deepseek-key"
k.AddQuickProvider(config)

// Manual setup
provider := deepseek.NewProvider(deepseek.Config{
    APIKey:  "sk-your-deepseek-key",
    Model:   "deepseek-chat",        // or "deepseek-coder"
    Timeout: 30 * time.Second,
})
```

**Features**:
- ✅ Fast response times
- ✅ Cost-effective
- ✅ Good at reasoning and code
- ✅ Tool calling support
- ✅ Automatic token counting

**Models**: `deepseek-chat`, `deepseek-coder`
**API Docs**: https://platform.deepseek.com/api-docs/

### 2. OpenRouter

**Best for**: Access to multiple premium models (Claude, GPT-4, etc.) with unified API.

```go
// Quick setup with Claude
config := kattie.OpenRouterClaudePreset
config.APIKey = "sk-or-your-openrouter-key"
k.AddQuickProvider(config)

// Quick setup with GPT-4
config := kattie.OpenRouterGPT4Preset
config.APIKey = "sk-or-your-openrouter-key"
k.AddQuickProvider(config)

// Manual setup
provider := openrouter.NewProvider(openrouter.Config{
    APIKey:   "sk-or-your-openrouter-key",
    Model:    "anthropic/claude-3.5-sonnet",
    Timeout:  60 * time.Second,
    SiteName: "My App",
    SiteURL:  "https://myapp.com",
})
```

**Features**:
- ✅ Access to 200+ models
- ✅ Claude, GPT-4, Gemini, and more
- ✅ Unified API interface
- ✅ Real-time model availability
- ✅ Usage analytics
- ✅ Tool calling support

**Popular Models**:
- `anthropic/claude-3.5-sonnet`
- `openai/gpt-4-turbo`
- `google/gemini-pro`
- `meta-llama/llama-3.1-70b-instruct`

**API Docs**: https://openrouter.ai/docs

## 🔄 Provider Fallback System

Kattie automatically tries providers in priority order:

```go
// Priority 1: DeepSeek (fastest, cheapest)
// Priority 2: OpenRouter (premium models, backup)

k, err := kattie.NewWithProviders(config, map[kattie.ProviderType]string{
    kattie.ProviderTypeDeepSeek:   "sk-deepseek-key",    // Priority 1
    kattie.ProviderTypeOpenRouter: "sk-openrouter-key",  // Priority 2
})

// If DeepSeek fails → automatically tries OpenRouter
response, err := k.Chat(ctx, sessionID, userMessage)
```

**Fallback triggers**:
- API errors (rate limits, timeouts)
- Provider health check failures
- Network connectivity issues
- Invalid API keys

## 🛠️ Advanced Configuration

### Custom Timeouts and Models

```go
providerConfigs := []kattie.QuickProviderConfig{
    {
        Type:     kattie.ProviderTypeDeepSeek,
        APIKey:   "sk-deepseek-key",
        Model:    "deepseek-coder",  // Use coder model for coding tasks
        Priority: 1,
        Timeout:  15 * time.Second,  // Faster timeout
    },
    {
        Type:     kattie.ProviderTypeOpenRouter,
        APIKey:   "sk-openrouter-key",
        Model:    "openai/gpt-4-turbo",  // Use GPT-4 for complex tasks
        Priority: 2,
        Timeout:  120 * time.Second,     // Longer timeout for complex requests
        SiteName: "My Coding Assistant",
        SiteURL:  "https://myapp.com",
    },
}
```

### Provider Health Monitoring

```go
// Check provider health
stats := k.GetProviderStats()
for provider, stat := range stats {
    fmt.Printf("%s: %s\n", provider, 
        map[bool]string{true: "✅ Healthy", false: "❌ Unhealthy"}[stat.IsHealthy])
}

// Get provider list
providers := k.ListProviders()
fmt.Printf("Available providers: %v\n", providers)
```

## 💡 Usage Examples

### Basic Chat

```go
response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
    Content:  "Explain quantum computing in simple terms",
    Username: "user123",
}, kattie.ChatOptions{
    Temperature: 0.7,
    MaxTokens:   500,
})

if err != nil {
    log.Printf("Chat failed: %v", err)
    return
}

fmt.Printf("Response: %s\n", response.Content)
if response.Metadata != nil {
    if provider, ok := response.Metadata["provider"]; ok {
        fmt.Printf("Provider used: %s\n", provider)
    }
}
```

### Code Generation

```go
response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
    Content: "Write a Go function to reverse a string",
}, kattie.ChatOptions{
    Temperature: 0.2,  // Lower temperature for code
    MaxTokens:   1000,
})
```

### Creative Writing

```go
response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
    Content: "Write a short story about a robot learning to paint",
}, kattie.ChatOptions{
    Temperature: 0.9,  // Higher temperature for creativity
    MaxTokens:   2000,
})
```

## 🚦 Testing

### Environment Variables

```bash
# Set your API keys
export DEEPSEEK_API_KEY="sk-your-deepseek-key"
export OPENROUTER_API_KEY="sk-or-your-openrouter-key"

# Test basic functionality
go run examples/basic/main.go

# Test provider system
go run examples/providers/main.go

# Test simple setup
go run examples/simple/main.go
```

### Mock Testing

```go
// For testing without API keys
go run examples/providers/main.go
// Automatically falls back to mock providers
```

## 📊 Cost Comparison

| Provider | Model | Input (1M tokens) | Output (1M tokens) | Speed | Quality |
|----------|-------|-------------------|-------------------|-------|---------|
| DeepSeek | deepseek-chat | $0.14 | $0.28 | ⚡⚡⚡ | ⭐⭐⭐⭐ |
| OpenRouter | claude-3.5-sonnet | $3.00 | $15.00 | ⚡⚡ | ⭐⭐⭐⭐⭐ |
| OpenRouter | gpt-4-turbo | $10.00 | $30.00 | ⚡ | ⭐⭐⭐⭐⭐ |

*Prices are approximate and may change. Check provider websites for current pricing.*

## 🔒 Security Best Practices

### API Key Management

```go
// ✅ Good - Use environment variables
apiKey := os.Getenv("DEEPSEEK_API_KEY")

// ❌ Bad - Don't hardcode keys
apiKey := "sk-hardcoded-key-bad"
```

### Request Limiting

```go
// Configure reasonable timeouts
config := kattie.QuickProviderConfig{
    Type:    kattie.ProviderTypeDeepSeek,
    APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
    Timeout: 30 * time.Second,  // Prevent hanging requests
}
```

## 🔧 Troubleshooting

### Common Issues

1. **"No providers configured"**
   ```go
   // Make sure to add providers before calling Chat()
   k.AddQuickProvider(config)
   ```

2. **"All providers failed"**
   ```go
   // Check API keys and network connectivity
   stats := k.GetProviderStats()  // Check provider health
   ```

3. **"Rate limit exceeded"**
   ```go
   // Providers automatically fallback, but you can add delays:
   time.Sleep(time.Second)
   response, err := k.Chat(ctx, sessionID, userMessage)
   ```

4. **"Context deadline exceeded"**
   ```go
   // Increase timeout in provider config
   config.Timeout = 60 * time.Second
   ```

### Debug Mode

```go
// Enable debug logging
logger, _ := zap.NewDevelopment()
// Set logger in Kattie config (when available in future versions)
```

## 🚀 Coming Soon

### Planned Providers
- **OpenAI Direct** - Direct OpenAI API integration
- **Anthropic Direct** - Direct Claude API integration  
- **Google Gemini** - Direct Gemini API integration
- **Ollama Local** - Local model support
- **Azure OpenAI** - Enterprise Azure integration
- **AWS Bedrock** - AWS managed models

### Planned Features
- **Load balancing** - Distribute requests across providers
- **Cost tracking** - Monitor spending per provider
- **Response caching** - Cache responses to reduce costs
- **Custom retry policies** - Configurable retry logic
- **Performance monitoring** - Track response times and success rates

## 💬 Support

- **Documentation**: See main README.md
- **Examples**: Check `examples/` directory
- **Issues**: Report on GitHub
- **Provider-specific docs**: Check provider websites for API documentation

---

*Happy coding with Kattie! 🚀*