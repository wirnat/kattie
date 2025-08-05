# Kattie - LLM Wrapper for Go

Kattie adalah Go package/library wrapper untuk Large Language Models (LLM) yang memungkinkan developer mengintegrasikan berbagai model LLM dengan mudah ke dalam project mereka.

## Features

### ✅ Phase 1: Core Foundation (COMPLETED)

#### 🎯 Session Management with Redis
- ✅ Redis-based session storage
- ✅ Conversation history management  
- ✅ Session lifecycle management (create, retrieve, update, delete)
- ✅ Automatic history injection ke LLM API calls
- ✅ Session configuration (TTL, max messages, etc.)

#### 🔧 Multi-LLM Provider System 
- ✅ Provider abstraction interface
- ✅ Priority-based provider selection
- ✅ Automatic fallback mechanism
- ✅ Provider health checking
- ✅ Provider management
- ✅ **DeepSeek integration** (fast, cost-effective)
- ✅ **OpenRouter integration** (200+ models access)
- ✅ One-liner setup with API keys
- ✅ Quick provider configuration system

### ✅ Phase 2: Usage Tracking & Analytics (COMPLETED)

#### 📊 Usage Tracking & Token Monitoring
- ✅ **Real-time token counting** (input + output tokens)
- ✅ **Session-level usage tracking** with detailed analytics
- ✅ **Period-based usage reports** (daily, weekly, monthly)  
- ✅ **Provider-specific usage breakdown** and comparison
- ✅ **Cost estimation & calculation** with configurable rates
- ✅ **Usage alerts & thresholds** for cost management
- ✅ **Historical usage data storage** in Redis
- ✅ **Data export functionality** (JSON, CSV formats)
- ✅ **Comprehensive analytics API** for custom reporting
- ✅ **Interactive analytics tools** and examples

### ✅ Phase 3: Intent System as Tool Call (COMPLETED)

#### 🎯 Intent System & Custom Functions
- ✅ **Interface-based intent system** for easy custom function creation
- ✅ **Automatic tool call generation** from intent definitions
- ✅ **Parameter validation & type safety** with struct tags
- ✅ **JSON schema generation** from Go structs automatically
- ✅ **Multi-intent execution** with parallel and sequential support
- ✅ **Intent registration & management** with metadata
- ✅ **Execution tracking & analytics** for performance monitoring
- ✅ **Error handling & response processing** with structured responses
- ✅ **Intent lifecycle management** (enable/disable intents)
- ✅ **Comprehensive examples** (weather, calculator, todo management)

### ✅ Phase 4: Middleware System (COMPLETED)

#### 🛡️ Processing Chain & Validation
- ✅ **Chain of Responsibility pattern** for middleware execution
- ✅ **Global & intent-specific middleware** support
- ✅ **Priority-based execution** with configurable ordering
- ✅ **Built-in middleware collection**:
  - **Authentication & Authorization** - Token validation, user permissions
  - **Rate Limiting** - Global and per-intent request throttling
  - **Parameter Validation** - Automatic input validation
  - **Request Logging** - Structured logging with sanitization
  - **Timing & Performance** - Execution time measurement
  - **Error Handling** - User-friendly error transformation
- ✅ **Custom middleware support** with simple interface
- ✅ **Context passing** for data sharing between middlewares
- ✅ **Middleware analytics** and execution statistics
- ✅ **Conditional middleware** based on request context
- ✅ **Comprehensive examples** for both simple and advanced use cases

### ✅ Phase 5: Security System (COMPLETED)

#### 🔒 Advanced Security & Threat Protection
- ✅ **IP Blocking & Reputation System** - Automatic IP-based threat prevention
- ✅ **Spam Detection & Content Analysis** - Multi-pattern spam identification
- ✅ **Threat Analysis Engine** - SQL injection, XSS, command injection detection
- ✅ **Honeypot & Fraud Detection** - Attacker trapping and behavioral analysis
- ✅ **Security Middleware Integration** - Seamless integration with middleware chain
- ✅ **Advanced Rate Limiting** - Burst protection and adaptive throttling
- ✅ **Security Analytics & Monitoring** - Real-time threat reporting
- ✅ **Whitelisting & Blacklisting** - IP and user-based access control
- ✅ **Security Event Logging** - Structured security event tracking
- ✅ **Comprehensive examples** for both simple and advanced security scenarios

### ✅ Phase 6: Debug UI System (COMPLETED)

#### 🐛 Web-based Debugging & Real-time Monitoring
- ✅ **Real-time Web UI** - Elegant debugging interface at `http://localhost:8080`
- ✅ **Live Chat Tracing** - Monitor chat flow and LLM responses in real-time
- ✅ **Intent Execution Monitoring** - Track all intent calls with parameters and results
- ✅ **Middleware Chain Visualization** - View middleware execution with timing details
- ✅ **Security Event Dashboard** - Monitor threats, blocks, and security analytics
- ✅ **Provider Performance Metrics** - Track LLM provider response times and costs
- ✅ **System Health Monitoring** - Memory usage, goroutines, connection counts
- ✅ **WebSocket Real-time Updates** - Live updates without page refresh
- ✅ **Event Stream & Filtering** - Comprehensive event logging with type filtering
- ✅ **Debug Trace Integration** - Complete request tracing from start to finish

### 🚧 Phase 7: Future Features (PLANNED)
- Reinforcement Learning System

## Quick Start

### Installation

```bash
go get github.com/wirnat/kattie
```

### Basic Usage

#### 🚀 Super Simple Setup (Recommended)

```go
package main

import (
    "context"
    "fmt"
    "os"
    "time"
    
    "github.com/wirnat/kattie"
)

func main() {
    // One-liner setup with API keys!
    apiKeys := map[kattie.ProviderType]string{
        kattie.ProviderTypeDeepSeek:   os.Getenv("DEEPSEEK_API_KEY"),
        kattie.ProviderTypeOpenRouter: os.Getenv("OPENROUTER_API_KEY"),
    }

    k, err := kattie.NewWithProviders(kattie.Config{
        Redis: kattie.RedisConfig{Address: "localhost:6379"},
        Session: kattie.SessionConfig{TTL: 1 * time.Hour},
        Usage: kattie.DefaultUsageConfig(), // Enable usage tracking
        Intent: kattie.DefaultIntentConfig(), // Enable intent system
        Middleware: kattie.DefaultMiddlewareConfig(), // Enable middleware system
        Security: kattie.DefaultSecurityConfig(), // Enable security system
        Debug: kattie.DefaultDebugConfig(), // Enable debug UI system
    }, apiKeys)
    if err != nil {
        panic(err)
    }

    // Register custom intents (optional)
    weatherIntent := &WeatherIntent{} // Your custom intent
    k.RegisterIntent(weatherIntent, 
        kattie.WithCategory("information"),
        kattie.WithTags("weather", "location"))

    // Create session and chat
    sessionID := k.NewSession()
    ctx := context.Background()

    // LLM can now use your custom intents automatically!
    response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
        Content:  "What's the weather in Tokyo and calculate 15 * 7?",
        Username: "user123",
    }, kattie.ChatOptions{
        Temperature: 0.7,
        MaxTokens:   500,
    })
    if err != nil {
        panic(err)
    }

    fmt.Printf("Response: %s\n", response.Content)
    
    // Check which provider was used
    if response.Metadata != nil {
        if provider, ok := response.Metadata["provider"]; ok {
            fmt.Printf("Provider: %s\n", provider)
        }
    }

    // Get usage analytics
    if sessionUsage, err := k.GetSessionUsage(ctx, sessionID); err == nil {
        fmt.Printf("Usage: %d tokens, $%.4f cost\n", 
            sessionUsage.TotalTokens, sessionUsage.TotalCost)
    }

    // Get today's usage summary
    if todayUsage, err := k.GetTodayUsage(ctx); err == nil {
        fmt.Printf("Today's total: %d tokens, $%.4f cost\n", 
            todayUsage.TotalTokens, todayUsage.TotalCost)
    }
}
```

#### ⚙️ Configuration-based Setup

```go
// More control over provider configuration
k, err := kattie.New(kattie.Config{...})

providerConfigs := []kattie.QuickProviderConfig{
    {
        Type:     kattie.ProviderTypeDeepSeek,
        APIKey:   os.Getenv("DEEPSEEK_API_KEY"),
        Priority: 1,  // Primary provider
        Timeout:  30 * time.Second,
    },
    {
        Type:     kattie.ProviderTypeOpenRouter,
        APIKey:   os.Getenv("OPENROUTER_API_KEY"),
        Model:    "anthropic/claude-3.5-sonnet",
        Priority: 2,  // Fallback provider
        Timeout:  60 * time.Second,
        SiteName: "My App",
        SiteURL:  "https://myapp.com",
    },
}

k.AddQuickProviders(providerConfigs)
```

## Testing

### Prerequisites

1. **API Keys** (get free keys from providers):
   ```bash
   # DeepSeek (recommended - fast & cheap)
   export DEEPSEEK_API_KEY="sk-your-deepseek-key"
   
   # OpenRouter (optional - access to 200+ models)
   export OPENROUTER_API_KEY="sk-or-your-openrouter-key"
   ```

2. **Redis Server** (for session management):
   ```bash
   # Using Docker
   docker run -d -p 6379:6379 redis:alpine
   
   # Or install locally
   # macOS: brew install redis
   # Ubuntu: sudo apt install redis-server
   ```

### Security System

Kattie includes an enterprise-grade security system with IP blocking, spam detection, threat analysis, and honeypot systems:

```go
// Check security stats
stats := k.GetSecurityStats()
fmt.Printf("Blocked IPs: %d, Threats: %d\n", stats.BlockedIPsCount, stats.ThreatPatternsCount)

// Analyze content for spam/threats
spamScore, _ := k.AnalyzeContent("BUY NOW!!! CLICK HERE!!!", "user123")
fmt.Printf("Spam score: %.2f\n", spamScore)

// Manual IP management
k.BlockIP("203.0.113.1", "Suspicious activity")
k.AddIPToWhitelist("192.168.1.0/24")

// Check IP reputation
reputation := k.GetIPReputation("8.8.8.8")
blocked := k.IsIPBlocked("203.0.113.1")
```

### Run Examples

```bash
# Setup dependencies
cd pkg/kattie
go mod tidy

# Basic example (with mock providers)
go run examples/basic/main.go

# Provider system demo (DeepSeek + OpenRouter)
go run examples/providers/main.go

# Simple setup patterns
go run examples/simple/main.go

# Usage tracking & analytics demo
go run examples/usage_tracking/main.go

# Interactive usage analytics
go run examples/usage_analytics/main.go

# Intent system comprehensive demo
go run examples/intent_system/main.go

# Simple intent creation example
go run examples/simple_intent/main.go

# Comprehensive middleware system demo
go run examples/middleware_demo/main.go

# Simple middleware creation example
go run examples/simple_middleware/main.go

# Simple security system demo
go run examples/simple_security/main.go

# Comprehensive security system demo  
go run examples/security_demo/main.go

# Simple debug UI system demo
go run examples/simple_debug/main.go

# Comprehensive debug system demo
go run examples/debug_demo/main.go
```

### Expected Output

```
🚀 Kattie Basic Usage Example
================================
✅ Registered providers: [gpt-4 claude-3]

📝 Created session: 550e8400-e29b-41d4-a716-446655440000

💬 User (1): Hello, I'm testing the Kattie LLM wrapper!
🤖 Assistant: Hello! This is a mock response from gpt-4 provider. You said: Hello, I'm testing the Kattie LLM wrapper!
   📊 Message ID: mock-1704067200
   ⏰ Timestamp: 15:04:05

💬 User (2): How does session management work?
🤖 Assistant: Hello! This is a mock response from gpt-4 provider. You said: How does session management work?
   📊 Message ID: mock-1704067201
   ⏰ Timestamp: 15:04:06

📚 Session History:
===================
1. [15:04:05] user: Hello, I'm testing the Kattie LLM wrapper!
2. [15:04:05] assistant: Hello! This is a mock response from gpt-4 provider...
3. [15:04:06] user: How does session management work?
4. [15:04:06] assistant: Hello! This is a mock response from gpt-4 provider...

✨ Demo completed successfully!
```

## Architecture

### Core Components

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   Kattie Core   │────│ Session Manager  │────│     Redis       │
└─────────────────┘    └──────────────────┘    └─────────────────┘
          │
          ▼
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│ Provider Manager│────│   LLM Provider   │────│   External API  │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

### Session Management Flow

```
User Input → Session Lookup → Add to History → Send to LLM → Store Response → Return
     ▲                                                              │
     └──────────────── Conversation Context ──────────────────────┘
```

## Implementing Custom Providers

```go
type YourProvider struct {
    apiKey string
    client *http.Client
}

func (p *YourProvider) Name() string {
    return "your-provider"
}

func (p *YourProvider) Chat(ctx context.Context, messages kattie.Messages, options kattie.ChatOptions) (*kattie.Message, error) {
    // Implement your LLM API call here
    // Convert messages to your API format
    // Send request and get response
    // Convert response back to kattie.Message
}

func (p *YourProvider) CountTokens(messages kattie.Messages) (int, error) {
    // Implement token counting logic
}

func (p *YourProvider) IsHealthy(ctx context.Context) bool {
    // Implement health check
}
```

## Configuration

### Redis Configuration
```go
Redis: kattie.RedisConfig{
    Address:  "localhost:6379",  // Redis server address
    Password: "",                // Redis password (if required)
    DB:       0,                // Redis database number
}
```

### Session Configuration
```go
Session: kattie.SessionConfig{
    TTL:         3 * time.Hour,  // Session expiration time
    MaxMessages: 100,            // Maximum messages per session
    Prefix:      "kattie:session:", // Redis key prefix
}
```

## Error Handling

```go
response, err := k.Chat(ctx, sessionID, userMessage)
if err != nil {
    switch {
    case errors.Is(err, kattie.ErrSessionNotFound):
        // Handle session not found
    case errors.Is(err, kattie.ErrRedisNotConfigured):
        // Handle Redis connection issues
    default:
        // Handle other errors
    }
}
```

## Development Status

### ✅ Completed Features
- ✅ **Core session management** - Full Redis-based session persistence
- ✅ **Multi-provider system** - DeepSeek + OpenRouter with automatic fallback  
- ✅ **Redis integration** - Session storage with TTL and cleanup
- ✅ **Provider fallback** - Automatic failover between providers
- ✅ **Health monitoring** - Provider health checks and statistics
- ✅ **One-liner setup** - Super simple configuration with API keys
- ✅ **Comprehensive examples** - Multiple usage patterns and demos

### 🚧 In Development
- 🚧 **Usage tracking** - Token monitoring and cost calculation (Next: Phase 2)
- 🚧 **Intent system** - Tool call interface for custom functions
- 🚧 **Middleware system** - Request/response processing pipeline  
- 🚧 **Security features** - Rate limiting and spam protection

### 🔮 Planned Features
- 🔮 **Additional providers** - OpenAI Direct, Anthropic Direct, Gemini
- 🔮 **Reinforcement learning** - AI improvement over time
- 🔮 **Performance optimization** - Caching, load balancing, cost optimization

## 🐛 Debug System Usage Example

```go
// Enable debug system in configuration
config := kattie.Config{
    Debug: kattie.DebugConfig{
        Enabled:       true,
        WebPort:       8080,
        WebHost:       "localhost",
        EnableWebUI:   true,
        EnableTracing: true,
    },
    // ... other configs
}

k, _ := kattie.New(config)

// Debug web UI is automatically available at http://localhost:8080
fmt.Printf("🐛 Debug UI available at: %s\n", k.GetDebugURL())

// Log custom debug events
k.LogDebugEvent("custom", "action", "User performed action", map[string]interface{}{
    "user_id": "123",
    "action":  "button_click",
})

// Get real-time metrics
metrics := k.GetDebugMetrics()
fmt.Printf("📊 Total Requests: %d\n", metrics.TotalRequests)
fmt.Printf("💰 Token Cost: $%.4f\n", metrics.TokenCost)

// Get recent debug events
events := k.GetDebugEvents(10)
for _, event := range events {
    fmt.Printf("🔍 [%s] %s: %s\n", event.Type, event.Category, event.Message)
}

// Check system status
if k.IsDebugUIRunning() {
    fmt.Println("✅ Debug UI is running and monitoring system")
}
```

## 📊 Current Capabilities

| Feature | Status | Description |
|---------|--------|-------------|
| **Session Management** | ✅ Ready | Redis-based conversation history |
| **DeepSeek Integration** | ✅ Ready | Fast, cost-effective LLM |  
| **OpenRouter Integration** | ✅ Ready | 200+ models via unified API |
| **Provider Fallback** | ✅ Ready | Automatic failover system |
| **Health Monitoring** | ✅ Ready | Provider status tracking |
| **Token Counting** | ✅ Ready | Real-time token usage tracking |
| **Usage Analytics** | ✅ Ready | Comprehensive usage & cost analytics |
| **Cost Calculation** | ✅ Ready | Provider-specific cost estimation |
| **Data Export** | ✅ Ready | JSON/CSV export functionality |
| **Period Reports** | ✅ Ready | Daily/weekly/monthly usage reports |
| **Intent System** | ✅ Ready | Custom function integration with LLM |
| **Tool Calling** | ✅ Ready | Automatic LLM tool call generation |
| **Parameter Validation** | ✅ Ready | Type-safe intent parameter validation |
| **Intent Analytics** | ✅ Ready | Intent execution tracking & statistics |
| **Middleware System** | ✅ Ready | Chain of Responsibility processing |
| **Authentication** | ✅ Ready | Built-in auth & authorization middleware |
| **Rate Limiting** | ✅ Ready | Global & intent-specific throttling |
| **Request Logging** | ✅ Ready | Structured logging with sanitization |
| **Custom Middleware** | ✅ Ready | Easy custom middleware creation |
| **Security System** | ✅ Ready | Advanced anti-spam & threat protection |
| **Debug UI System** | ✅ Ready | Web-based debugging & real-time monitoring |

## Contributing

1. Fork the repository
2. Create your feature branch
3. Follow the existing code patterns
4. Add tests for new features
5. Submit a pull request

## License

MIT License - see LICENSE file for details.