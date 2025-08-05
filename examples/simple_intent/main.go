package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/wirnat/kattie"
)

// SimpleGreetingIntent demonstrates how to create a basic intent
type SimpleGreetingIntent struct{}

// GreetingParams defines the parameters for the greeting intent
type GreetingParams struct {
	Name     string `json:"name" validate:"required" description:"Name of the person to greet" example:"Alice"`
	Language string `json:"language,omitempty" enum:"english,spanish,french,indonesian" description:"Language for greeting" example:"english"`
}

// Code returns the unique identifier for this intent
func (g *SimpleGreetingIntent) Code() string {
	return "greet_person"
}

// Description returns a human-readable description
func (g *SimpleGreetingIntent) Description() string {
	return "Greet a person in different languages"
}

// Parameters returns the parameter schema
func (g *SimpleGreetingIntent) Parameters() interface{} {
	return GreetingParams{}
}

// Handle executes the greeting intent
func (g *SimpleGreetingIntent) Handle(ctx context.Context, params map[string]interface{}) (*kattie.IntentResponse, error) {
	// Extract parameters
	name, ok := params["name"].(string)
	if !ok || name == "" {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "name parameter is required",
		}, nil
	}

	language, _ := params["language"].(string)
	if language == "" {
		language = "english"
	}

	// Generate greeting based on language
	greeting := generateGreeting(name, language)

	return &kattie.IntentResponse{
		Success: true,
		Data: map[string]interface{}{
			"name":     name,
			"language": language,
			"greeting": greeting,
		},
		Message: greeting,
		Metadata: map[string]interface{}{
			"intent_type": "greeting",
			"timestamp":   time.Now().Format(time.RFC3339),
		},
	}, nil
}

// generateGreeting creates a greeting in the specified language
func generateGreeting(name, language string) string {
	switch language {
	case "spanish":
		return fmt.Sprintf("¡Hola %s! ¿Cómo estás?", name)
	case "french":
		return fmt.Sprintf("Bonjour %s! Comment allez-vous?", name)
	case "indonesian":
		return fmt.Sprintf("Halo %s! Apa kabar?", name)
	default: // english
		return fmt.Sprintf("Hello %s! How are you doing?", name)
	}
}

func main() {
	fmt.Println("🚀 Simple Intent Example")
	fmt.Println("========================")

	// Check for API keys
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	openrouterKey := os.Getenv("OPENROUTER_API_KEY")

	if deepseekKey == "" && openrouterKey == "" {
		fmt.Println("⚠️  No API keys found. Please set DEEPSEEK_API_KEY or OPENROUTER_API_KEY")
		fmt.Println("   This example requires an LLM provider to demonstrate tool calling.")
		return
	}

	// Simple Kattie configuration with intent system
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
		},
		Intent: kattie.DefaultIntentConfig(),
		Usage:  kattie.DefaultUsageConfig(),
	}

	// Initialize Kattie
	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to create Kattie: %v", err)
	}

	// Add provider
	if deepseekKey != "" {
		k.AddQuickProvider(kattie.QuickProviderConfig{
			Type:     kattie.ProviderTypeDeepSeek,
			APIKey:   deepseekKey,
			Priority: 1,
		})
		fmt.Println("✅ DeepSeek provider added")
	} else if openrouterKey != "" {
		k.AddQuickProvider(kattie.QuickProviderConfig{
			Type:     kattie.ProviderTypeOpenRouter,
			APIKey:   openrouterKey,
			Priority: 1,
		})
		fmt.Println("✅ OpenRouter provider added")
	}

	// Register our simple greeting intent
	greetingIntent := &SimpleGreetingIntent{}
	err = k.RegisterIntent(greetingIntent,
		kattie.WithCategory("social"),
		kattie.WithTags("greeting", "multilingual", "simple"),
		kattie.WithExamples(
			kattie.IntentExample{
				Description: "Greet someone in English",
				Parameters: map[string]interface{}{
					"name":     "Alice",
					"language": "english",
				},
				ExpectedResult: "Hello Alice! How are you doing?",
			},
			kattie.IntentExample{
				Description: "Greet someone in Spanish",
				Parameters: map[string]interface{}{
					"name":     "Carlos",
					"language": "spanish",
				},
				ExpectedResult: "¡Hola Carlos! ¿Cómo estás?",
			},
		),
	)
	if err != nil {
		log.Fatalf("Failed to register greeting intent: %v", err)
	}

	fmt.Println("✅ Greeting intent registered successfully!")
	fmt.Printf("🔧 Available intents: %v\n", k.ListIntents())

	// Test the intent system
	ctx := context.Background()
	sessionID := k.NewSession()

	fmt.Printf("\n💬 Testing Intent System (Session: %s)\n", sessionID[:8]+"...")
	fmt.Println(strings.Repeat("=", 40))

	// Test cases
	testCases := []string{
		"Please greet me! My name is John.",
		"Can you say hello to Maria in Spanish?",
		"Greet someone named Pierre in French.",
		"Say hello to Budi in Indonesian.",
	}

	for i, testCase := range testCases {
		fmt.Printf("\n🧪 Test %d:\n", i+1)
		fmt.Printf("👤 User: %s\n", testCase)

		response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
			Content:  testCase,
			Username: "test_user",
		}, kattie.ChatOptions{
			Temperature: 0.7,
			MaxTokens:   200,
		})

		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("🤖 Assistant: %s\n", response.Content)

		// Show tool usage if any
		if len(response.ToolCalls) > 0 {
			fmt.Printf("🔧 Used tool: %s\n", response.ToolCalls[0].Function.Name)
		}
	}

	// Show intent statistics
	fmt.Println("\n📊 Intent Statistics:")
	stats := k.GetIntentStats()
	for intentCode, stat := range stats {
		stat.CalculateSuccessRate()
		fmt.Printf("   %s: %d executions (%.1f%% success)\n",
			intentCode, stat.TotalExecutions, stat.SuccessRate)
	}

	fmt.Println("\n✅ Simple Intent Example Completed!")
	fmt.Println("💡 Key Takeaways:")
	fmt.Println("   - Creating an intent requires implementing 4 methods: Code(), Description(), Parameters(), Handle()")
	fmt.Println("   - Parameter validation is automatic based on struct tags")
	fmt.Println("   - LLM automatically calls your intent when appropriate")
	fmt.Println("   - Intent responses are converted to natural language by the LLM")
}
