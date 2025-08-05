package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/wirnat/kattie"
)

func main() {
	fmt.Println("🚀 Kattie Simple Setup Demo")
	fmt.Println("============================")

	// Method 1: Super Simple Setup with NewWithProviders
	fmt.Println("\n📦 Method 1: One-liner setup with API keys")
	demonstrateSimpleSetup()

	// Method 2: Configuration-based setup
	fmt.Println("\n⚙️  Method 2: Configuration-based setup")
	demonstrateConfigSetup()

	// Method 3: Manual provider registration (most control)
	fmt.Println("\n🔧 Method 3: Manual provider registration")
	demonstrateManualSetup()
}

func demonstrateSimpleSetup() {
	// Get API keys from environment
	apiKeys := map[kattie.ProviderType]string{
		kattie.ProviderTypeDeepSeek:   os.Getenv("DEEPSEEK_API_KEY"),
		kattie.ProviderTypeOpenRouter: os.Getenv("OPENROUTER_API_KEY"),
	}

	// One-liner setup with automatic provider configuration!
	k, err := kattie.NewWithProviders(kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
		},
		Session: kattie.SessionConfig{
			TTL: 1 * time.Hour,
		},
	}, apiKeys)

	if err != nil {
		log.Printf("Failed to setup Kattie: %v", err)
		return
	}

	fmt.Printf("✅ Kattie configured with providers: %v\n", k.ListProviders())

	if len(k.ListProviders()) > 0 {
		testChat(k, "Simple setup test: Hello!")
	} else {
		fmt.Println("⚠️  No API keys provided - skipping chat test")
	}
}

func demonstrateConfigSetup() {
	// Create Kattie instance
	k, err := kattie.New(kattie.Config{
		Session: kattie.SessionConfig{
			TTL: 30 * time.Minute,
		},
	})
	if err != nil {
		log.Printf("Failed to create Kattie: %v", err)
		return
	}

	// Add providers using QuickProviderConfig
	providerConfigs := []kattie.QuickProviderConfig{
		{
			Type:     kattie.ProviderTypeDeepSeek,
			APIKey:   os.Getenv("DEEPSEEK_API_KEY"),
			Priority: 1,
		},
		{
			Type:     kattie.ProviderTypeOpenRouter,
			APIKey:   os.Getenv("OPENROUTER_API_KEY"),
			Model:    "anthropic/claude-3.5-sonnet",
			Priority: 2,
			SiteName: "Kattie Demo",
			SiteURL:  "https://github.com/wirnat/kattie",
		},
	}

	// Add all providers
	for _, config := range providerConfigs {
		if config.APIKey != "" {
			if err := k.AddQuickProvider(config); err != nil {
				log.Printf("Failed to add %s provider: %v", config.Type, err)
				continue
			}
			fmt.Printf("✅ Added %s provider\n", config.Type)
		}
	}

	if len(k.ListProviders()) > 0 {
		testChat(k, "Config setup test: How are you?")
	} else {
		fmt.Println("⚠️  No API keys provided - skipping chat test")
	}
}

func demonstrateManualSetup() {
	_, err := kattie.New(kattie.Config{})
	if err != nil {
		log.Printf("Failed to create Kattie: %v", err)
		return
	}

	// Manual setup gives you full control
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	if deepseekKey != "" {
		// You can import and use providers directly
		// This is shown in providers_demo.go
		fmt.Println("✅ Manual setup available - see providers_demo.go for full example")
	} else {
		fmt.Println("⚠️  No DeepSeek API key - manual setup skipped")
	}
}

func testChat(k *kattie.Kattie, message string) {
	ctx := context.Background()
	sessionID := k.NewSession()

	fmt.Printf("💬 Testing chat: %s\n", message)

	userMessage := kattie.UserMessage{
		Content:  message,
		Username: "demo_user",
	}

	start := time.Now()
	response, err := k.Chat(ctx, sessionID, userMessage, kattie.ChatOptions{
		Temperature: 0.7,
		MaxTokens:   100,
	})
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("❌ Chat failed: %v\n", err)
		return
	}

	fmt.Printf("🤖 Response: %s\n", response.Content)
	fmt.Printf("⏰ Response time: %v\n", duration)

	if response.Metadata != nil {
		if provider, ok := response.Metadata["provider"]; ok {
			fmt.Printf("🏭 Provider used: %v\n", provider)
		}
	}
}

// Example of different setup patterns
func showSetupPatterns() {
	fmt.Println("\n📋 Available Setup Patterns:")
	fmt.Println("============================")

	fmt.Println(`
1. 🚀 One-liner Setup (Recommended for most users):
   apiKeys := map[kattie.ProviderType]string{
       kattie.ProviderTypeDeepSeek: "your-deepseek-key",
       kattie.ProviderTypeOpenRouter: "your-openrouter-key",
   }
   k, err := kattie.NewWithProviders(config, apiKeys)

2. ⚙️  Configuration-based Setup:
   k, err := kattie.New(config)
   k.AddQuickProvider(kattie.QuickProviderConfig{
       Type: kattie.ProviderTypeDeepSeek,
       APIKey: "your-key",
       Priority: 1,
   })

3. 🔧 Manual Setup (Full control):
   k, err := kattie.New(config)
   provider := deepseek.NewProvider(deepseek.Config{...})
   k.RegisterProvider(provider, kattie.ProviderConfig{...})

4. 📦 Preset-based Setup:
   config := kattie.DeepSeekPreset
   config.APIKey = "your-key"
   k.AddQuickProvider(config)
`)

	fmt.Println("Choose the pattern that best fits your needs!")
}
