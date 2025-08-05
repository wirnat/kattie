package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/wirnat/kattie"
)

// SimpleValidationMiddleware demonstrates basic custom middleware
type SimpleValidationMiddleware struct{}

func (s *SimpleValidationMiddleware) Name() string {
	return "simple_validation"
}

func (s *SimpleValidationMiddleware) Priority() int {
	return 50 // High priority - run early
}

func (s *SimpleValidationMiddleware) Process(ctx *kattie.MiddlewareContext) error {
	// Simple validation - ensure user has provided a name
	if ctx.UserID == "" {
		ctx.AddWarning("No user ID provided")
	}

	// Add processing time
	ctx.SetMetadata("validation_time", time.Now())

	fmt.Printf("🔍 Simple Validation: Processing intent '%s' for user '%s'\n",
		ctx.IntentCode, ctx.UserID)

	return nil
}

// SimpleGreetingIntent for testing
type SimpleGreetingIntent struct{}

func (g *SimpleGreetingIntent) Code() string {
	return "simple_greet"
}

func (g *SimpleGreetingIntent) Description() string {
	return "Simple greeting function"
}

func (g *SimpleGreetingIntent) Parameters() interface{} {
	return struct {
		Name string `json:"name" validate:"required" description:"Name to greet"`
	}{}
}

func (g *SimpleGreetingIntent) Handle(ctx context.Context, params map[string]interface{}) (*kattie.IntentResponse, error) {
	name, _ := params["name"].(string)
	if name == "" {
		name = "friend"
	}

	greeting := fmt.Sprintf("Hello %s! Nice to meet you!", name)

	return &kattie.IntentResponse{
		Success: true,
		Message: greeting,
		Data: map[string]interface{}{
			"greeting": greeting,
			"name":     name,
		},
	}, nil
}

func main() {
	fmt.Println("🚀 Simple Middleware Example")
	fmt.Println("============================")

	// Check for API key
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	openrouterKey := os.Getenv("OPENROUTER_API_KEY")

	if deepseekKey == "" && openrouterKey == "" {
		fmt.Println("⚠️  No API keys found. Please set DEEPSEEK_API_KEY or OPENROUTER_API_KEY")
		fmt.Println("   This example requires an LLM provider to demonstrate middleware.")
		return
	}

	// Simple configuration with middleware enabled
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
		},
		Intent: kattie.DefaultIntentConfig(),
		Middleware: kattie.MiddlewareSystemConfig{
			Enabled:                 true,
			EnableBuiltinAuth:       false, // Keep it simple - no auth required
			EnableBuiltinRateLimit:  false, // No rate limiting for this example
			EnableBuiltinLogging:    true,  // Enable logging to see middleware in action
			EnableBuiltinValidation: true,  // Enable parameter validation
			EnableBuiltinTiming:     true,  // Show timing information
			LogParameters:           true,  // Log parameters for demo
			RequireAuth:             false, // No authentication required
		},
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

	// Register our simple intent
	greetingIntent := &SimpleGreetingIntent{}
	err = k.RegisterIntent(greetingIntent, kattie.WithCategory("social"))
	if err != nil {
		log.Fatalf("Failed to register greeting intent: %v", err)
	}

	// Register our custom middleware
	customMiddleware := &SimpleValidationMiddleware{}
	err = k.RegisterMiddleware(customMiddleware, kattie.MiddlewareConfig{
		Name:        "simple_validation",
		Type:        kattie.MiddlewareTypeGlobal,
		Priority:    50,
		Description: "Simple validation middleware for demonstration",
		Author:      "Kattie Example",
		Tags:        []string{"validation", "simple", "demo"},
	})
	if err != nil {
		log.Fatalf("Failed to register custom middleware: %v", err)
	}

	fmt.Printf("✅ Middleware system ready with %d middlewares:\n", len(k.ListMiddlewares()))
	for _, middleware := range k.ListMiddlewares() {
		fmt.Printf("   - %s\n", middleware)
	}

	// Test the middleware system
	ctx := context.Background()
	sessionID := k.NewSession()

	fmt.Printf("\n💬 Testing Simple Middleware (Session: %s)\n", sessionID[:8]+"...")
	fmt.Println("=" + fmt.Sprintf("%50s", ""))

	// Test cases
	testCases := []string{
		"Please greet Alice!",
		"Say hello to Bob",
		"Greet someone named Charlie",
	}

	for i, testCase := range testCases {
		fmt.Printf("\n🧪 Test %d:\n", i+1)
		fmt.Printf("👤 User: %s\n", testCase)

		response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
			Content:  testCase,
			Username: "demo_user", // This will be used as UserID
		}, kattie.ChatOptions{
			Temperature: 0.7,
			MaxTokens:   200,
		})

		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("🤖 Assistant: %s\n", response.Content)

		// Show middleware information
		if len(response.ToolCalls) > 0 {
			fmt.Printf("🔧 Middleware processed tool call: %s\n",
				response.ToolCalls[0].Function.Name)
		}
	}

	fmt.Println("\n✅ Simple Middleware Example Completed!")
	fmt.Println("💡 What Happened:")
	fmt.Println("   1. Built-in timing middleware measured execution time")
	fmt.Println("   2. Built-in logging middleware logged the request")
	fmt.Println("   3. Custom validation middleware processed the request")
	fmt.Println("   4. Built-in validation middleware checked parameters")
	fmt.Println("   5. Intent executed successfully")
	fmt.Println("   6. Response returned through middleware chain")

	fmt.Println("\n🎯 Key Benefits:")
	fmt.Println("   - Consistent processing across all intents")
	fmt.Println("   - Easy to add validation, logging, auth, etc.")
	fmt.Println("   - No changes needed to intent code")
	fmt.Println("   - Configurable and extensible")
}
