package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/wirnat/kattie"
	"github.com/wirnat/kattie/providers/deepseek"
	"github.com/wirnat/kattie/providers/openrouter"
)

func main() {
	fmt.Println("🚀 Kattie Multi-Provider Demo (DeepSeek + OpenRouter)")
	fmt.Println("===================================================")

	// Get API keys from environment variables
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	openrouterKey := os.Getenv("OPENROUTER_API_KEY")

	if deepseekKey == "" && openrouterKey == "" {
		fmt.Println("⚠️  No API keys found. Please set DEEPSEEK_API_KEY or OPENROUTER_API_KEY")
		fmt.Println("   For demo purposes, we'll use mock responses")
		runMockDemo()
		return
	}

	// Create Kattie configuration with Redis
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
			DB:      0,
		},
		Session: kattie.SessionConfig{
			TTL:         1 * time.Hour,
			MaxMessages: 100,
		},
	}

	// Initialize Kattie
	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to initialize Kattie: %v", err)
	}

	// Register DeepSeek provider (Priority 1 - Primary)
	if deepseekKey != "" {
		deepseekProvider := deepseek.NewProvider(deepseek.Config{
			APIKey:  deepseekKey,
			Model:   "deepseek-chat",
			Timeout: 30 * time.Second,
		})

		k.RegisterProvider(deepseekProvider, kattie.ProviderConfig{
			Name:     "deepseek",
			Priority: 1, // Highest priority
			Model:    "deepseek-chat",
			Timeout:  30 * time.Second,
		})

		fmt.Println("✅ DeepSeek provider registered (Priority 1)")
	}

	// Register OpenRouter provider (Priority 2 - Fallback)
	if openrouterKey != "" {
		openrouterProvider := openrouter.NewProvider(openrouter.Config{
			APIKey:   openrouterKey,
			Model:    "anthropic/claude-3.5-sonnet", // or any model you prefer
			Timeout:  45 * time.Second,
			SiteName: "Kattie Demo",
			SiteURL:  "https://github.com/wirnat/kattie",
		})

		priority := 2
		if deepseekKey == "" {
			priority = 1 // Make OpenRouter primary if DeepSeek not available
		}

		k.RegisterProvider(openrouterProvider, kattie.ProviderConfig{
			Name:     "openrouter",
			Priority: priority,
			Model:    "anthropic/claude-3.5-sonnet",
			Timeout:  45 * time.Second,
		})

		fmt.Printf("✅ OpenRouter provider registered (Priority %d)\n", priority)
	}

	fmt.Printf("🔧 Registered providers: %v\n", k.ListProviders())
	fmt.Println()

	// Create session and start demo conversation
	sessionID := k.NewSession()
	fmt.Printf("📝 Created session: %s\n", sessionID)

	ctx := context.Background()

	// Demo conversations
	conversations := []struct {
		input       string
		description string
	}{
		{
			input:       "Hello! Can you introduce yourself and tell me which AI model you are?",
			description: "Basic introduction",
		},
		{
			input:       "What are the key differences between DeepSeek and Claude models?",
			description: "Model comparison question",
		},
		{
			input:       "Can you write a simple Go function to calculate fibonacci numbers?",
			description: "Code generation test",
		},
		{
			input:       "Explain the concept of provider fallback in simple terms",
			description: "Technical explanation",
		},
	}

	for i, conv := range conversations {
		fmt.Printf("\n💬 Test %d: %s\n", i+1, conv.description)
		fmt.Printf("User: %s\n", conv.input)

		userMessage := kattie.UserMessage{
			Content:  conv.input,
			Username: "demo_user",
		}

		// Send message with automatic provider fallback
		startTime := time.Now()
		response, err := k.Chat(ctx, sessionID, userMessage, kattie.ChatOptions{
			Temperature: 0.7,
			MaxTokens:   500,
		})
		duration := time.Since(startTime)

		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("🤖 Assistant: %s\n", response.Content)
		fmt.Printf("   📊 Message ID: %s\n", response.ID)
		fmt.Printf("   ⏰ Response time: %v\n", duration)

		// Show metadata if available
		if response.Metadata != nil {
			if model, ok := response.Metadata["model"]; ok {
				fmt.Printf("   🔧 Model used: %v\n", model)
			}
			if provider, ok := response.Metadata["provider"]; ok {
				fmt.Printf("   🏭 Provider: %v\n", provider)
			}
			if usage, ok := response.Metadata["usage"]; ok {
				if usageMap, ok := usage.(map[string]interface{}); ok {
					if totalTokens, ok := usageMap["total_tokens"]; ok {
						fmt.Printf("   🪙 Tokens used: %v\n", totalTokens)
					}
				}
			}
		}
	}

	// Show conversation history
	fmt.Println("\n📚 Session History Summary:")
	fmt.Println("============================")

	messages, err := k.GetMessages(ctx, sessionID)
	if err != nil {
		fmt.Printf("❌ Failed to get messages: %v\n", err)
	} else {
		userMsgs := messages.FilterByRole(kattie.RoleUser)
		assistantMsgs := messages.FilterByRole(kattie.RoleAssistant)

		fmt.Printf("📈 Total messages: %d (%d user, %d assistant)\n",
			len(messages), len(userMsgs), len(assistantMsgs))

		if len(assistantMsgs) > 0 {
			lastMsg := assistantMsgs[len(assistantMsgs)-1]
			if lastMsg.Metadata != nil {
				if provider, ok := lastMsg.Metadata["provider"]; ok {
					fmt.Printf("🏭 Last provider used: %v\n", provider)
				}
			}
		}
	}

	fmt.Println("\n✨ Multi-provider demo completed successfully!")
	fmt.Println("🔄 Fallback mechanism ensures high availability")
}

func runMockDemo() {
	fmt.Println("\n🎭 Running Mock Demo (No API Keys Required)")
	fmt.Println("==========================================")

	// Create basic config without Redis for simplicity
	config := kattie.Config{
		Session: kattie.SessionConfig{
			TTL:         30 * time.Minute,
			MaxMessages: 50,
		},
	}

	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to initialize Kattie: %v", err)
	}

	// Register mock providers
	mockDeepSeek := &MockProvider{name: "deepseek", model: "deepseek-chat"}
	k.RegisterProvider(mockDeepSeek, kattie.ProviderConfig{
		Name:     "deepseek",
		Priority: 1,
		Model:    "deepseek-chat",
	})

	mockOpenRouter := &MockProvider{name: "openrouter", model: "claude-3.5-sonnet"}
	k.RegisterProvider(mockOpenRouter, kattie.ProviderConfig{
		Name:     "openrouter",
		Priority: 2,
		Model:    "claude-3.5-sonnet",
	})

	fmt.Printf("✅ Mock providers registered: %v\n", k.ListProviders())

	sessionID := k.NewSession()
	ctx := context.Background()

	userMessage := kattie.UserMessage{
		Content:  "Hello! This is a mock demo of the multi-provider system.",
		Username: "demo_user",
	}

	response, err := k.Chat(ctx, sessionID, userMessage)
	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("\n💬 User: %s\n", userMessage.Content)
	fmt.Printf("🤖 Assistant (%s): %s\n", mockDeepSeek.name, response.Content)
	fmt.Println("\n✅ Mock demo completed! Set API keys for real testing.")
}

// MockProvider for demo without API keys
type MockProvider struct {
	name  string
	model string
}

func (m *MockProvider) Name() string {
	return m.name
}

func (m *MockProvider) Chat(ctx context.Context, messages kattie.Messages, options kattie.ChatOptions) (*kattie.Message, error) {
	response := fmt.Sprintf("Hello! This is a mock response from %s (%s). You said: %s",
		m.name, m.model, messages.GetLastMessage().Content)

	return &kattie.Message{
		ID:        fmt.Sprintf("mock-%s-%d", m.name, time.Now().Unix()),
		Role:      kattie.RoleAssistant,
		Content:   response,
		Timestamp: time.Now(),
		Metadata: map[string]interface{}{
			"provider": m.name,
			"model":    m.model,
			"mock":     true,
		},
	}, nil
}

func (m *MockProvider) CountTokens(messages kattie.Messages) (int, error) {
	total := 0
	for _, msg := range messages {
		total += len(msg.Content) / 4
	}
	return total, nil
}

func (m *MockProvider) IsHealthy(ctx context.Context) bool {
	return true
}
