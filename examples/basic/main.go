package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/wirnat/kattie"
)

// MockProvider is a simple mock provider for testing
type MockProvider struct {
	name string
}

func NewMockProvider(name string) *MockProvider {
	return &MockProvider{name: name}
}

func (m *MockProvider) Name() string {
	return m.name
}

func (m *MockProvider) Chat(ctx context.Context, messages kattie.Messages, options kattie.ChatOptions) (*kattie.Message, error) {
	// Simple mock response
	response := &kattie.Message{
		ID:        fmt.Sprintf("mock-%d", time.Now().Unix()),
		Role:      kattie.RoleAssistant,
		Content:   fmt.Sprintf("Hello! This is a mock response from %s provider. You said: %s", m.name, messages.GetLastMessage().Content),
		Timestamp: time.Now(),
	}

	// Simulate processing time
	time.Sleep(100 * time.Millisecond)

	return response, nil
}

func (m *MockProvider) CountTokens(messages kattie.Messages) (int, error) {
	// Simple token counting: roughly 4 characters per token
	totalChars := 0
	for _, msg := range messages {
		totalChars += len(msg.Content)
	}
	return totalChars / 4, nil
}

func (m *MockProvider) IsHealthy(ctx context.Context) bool {
	return true // Always healthy for mock
}

func main() {
	fmt.Println("🚀 Kattie Basic Usage Example")
	fmt.Println("================================")

	// Create Kattie configuration
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
			DB:      0,
		},
		Session: kattie.SessionConfig{
			TTL:         30 * time.Minute,
			MaxMessages: 50,
		},
	}

	// Initialize Kattie
	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to initialize Kattie: %v", err)
	}

	// Register mock providers with priorities
	gptProvider := NewMockProvider("gpt-4")
	k.RegisterProvider(gptProvider, kattie.ProviderConfig{
		Name:     "gpt-4",
		Priority: 1, // Highest priority
		Model:    "gpt-4",
		Timeout:  30 * time.Second,
	})

	claudeProvider := NewMockProvider("claude-3")
	k.RegisterProvider(claudeProvider, kattie.ProviderConfig{
		Name:     "claude-3",
		Priority: 2, // Lower priority (fallback)
		Model:    "claude-3-sonnet",
		Timeout:  30 * time.Second,
	})

	fmt.Printf("✅ Registered providers: %v\n", k.ListProviders())
	fmt.Println()

	// Create a new session
	sessionID := k.NewSession()
	fmt.Printf("📝 Created session: %s\n", sessionID)

	ctx := context.Background()

	// Example conversation
	conversations := []string{
		"Hello, I'm testing the Kattie LLM wrapper!",
		"How does session management work?",
		"Can you remember what I said before?",
		"That's great! Thank you for the demo.",
	}

	for i, userInput := range conversations {
		fmt.Printf("\n💬 User (%d): %s\n", i+1, userInput)

		// Create user message
		userMessage := kattie.UserMessage{
			Content:  userInput,
			Username: "demo_user",
		}

		// Send message with session management
		response, err := k.Chat(ctx, sessionID, userMessage)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("🤖 Assistant: %s\n", response.Content)
		fmt.Printf("   📊 Message ID: %s\n", response.ID)
		fmt.Printf("   ⏰ Timestamp: %s\n", response.Timestamp.Format("15:04:05"))
	}

	// Demonstrate session history
	fmt.Println("\n📚 Session History:")
	fmt.Println("===================")

	messages, err := k.GetMessages(ctx, sessionID)
	if err != nil {
		fmt.Printf("❌ Failed to get messages: %v\n", err)
	} else {
		for i, msg := range messages {
			fmt.Printf("%d. [%s] %s: %s\n",
				i+1,
				msg.Timestamp.Format("15:04:05"),
				string(msg.Role),
				msg.Content)
		}
	}

	// Demonstrate session listing
	fmt.Println("\n🗂  Active Sessions:")
	sessions, err := k.ListSessions(ctx)
	if err != nil {
		fmt.Printf("❌ Failed to list sessions: %v\n", err)
	} else {
		for i, session := range sessions {
			fmt.Printf("%d. %s\n", i+1, session)
		}
	}

	fmt.Println("\n✨ Demo completed successfully!")
	fmt.Println("🔄 Try running with Redis to see session persistence")
}
