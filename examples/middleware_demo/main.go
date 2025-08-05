package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/wirnat/kattie"
	"github.com/wirnat/kattie/examples/intents"
)

func main() {
	fmt.Println("🚀 Kattie Middleware System Demo")
	fmt.Println("=================================")

	// Check for API keys
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	openrouterKey := os.Getenv("OPENROUTER_API_KEY")

	if deepseekKey == "" && openrouterKey == "" {
		fmt.Println("⚠️  No API keys found. Please set DEEPSEEK_API_KEY or OPENROUTER_API_KEY")
		fmt.Println("   This demo requires LLM providers to test middleware functionality.")
		return
	}

	// Configure Kattie with comprehensive middleware system
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
			DB:      0,
		},
		Session: kattie.SessionConfig{
			TTL:         2 * time.Hour,
			MaxMessages: 100,
		},
		Usage:  kattie.DefaultUsageConfig(),
		Intent: kattie.DefaultIntentConfig(),
		Middleware: kattie.MiddlewareSystemConfig{
			Enabled:                 true,
			EnableBuiltinAuth:       true, // Enable authentication
			EnableBuiltinRateLimit:  true, // Enable rate limiting
			EnableBuiltinLogging:    true, // Enable logging
			EnableBuiltinValidation: true, // Enable validation
			EnableBuiltinTiming:     true, // Enable timing
			GlobalRateLimit: kattie.RateLimit{
				Requests: 10,          // 10 requests
				Window:   time.Minute, // per minute
				Enabled:  true,
			},
			RequireAuth:     true,  // Require authentication
			LogParameters:   true,  // Log parameters for demo
			LogResponse:     false, // Don't log response (privacy)
			ContinueOnError: false, // Stop on errors
			MaxErrors:       3,     // Max 3 errors before stopping
		},
	}

	// Initialize Kattie
	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to create Kattie: %v", err)
	}

	// Add providers
	if deepseekKey != "" {
		k.AddQuickProvider(kattie.QuickProviderConfig{
			Type:     kattie.ProviderTypeDeepSeek,
			APIKey:   deepseekKey,
			Priority: 1,
			Timeout:  30 * time.Second,
		})
		fmt.Println("✅ DeepSeek provider added")
	}

	if openrouterKey != "" {
		k.AddQuickProvider(kattie.QuickProviderConfig{
			Type:     kattie.ProviderTypeOpenRouter,
			APIKey:   openrouterKey,
			Model:    "anthropic/claude-3.5-sonnet",
			Priority: 2,
			Timeout:  60 * time.Second,
		})
		fmt.Println("✅ OpenRouter provider added")
	}

	// Register intents for testing
	weatherIntent := &intents.WeatherIntent{}
	calcIntent := &intents.CalculatorIntent{}
	todoIntent := intents.NewTodoIntent()

	k.RegisterIntent(weatherIntent, kattie.WithCategory("information"))
	k.RegisterIntent(calcIntent, kattie.WithCategory("utility"))
	k.RegisterIntent(todoIntent, kattie.WithCategory("productivity"))

	// Configure intent-specific permissions and rate limits
	k.SetIntentPermissions("get_weather", []string{"basic_access"})
	k.SetIntentPermissions("calculate", []string{"basic_access"})
	k.SetIntentPermissions("manage_todo", []string{"basic_access", "write_access"})

	// Set specific rate limits for intents
	k.SetIntentRateLimit("calculate", kattie.RateLimit{
		Requests: 5,
		Window:   time.Minute,
		Enabled:  true,
	})

	fmt.Printf("✅ Registered %d intents with middleware protection\n", len(k.ListIntents()))

	// Display middleware configuration
	fmt.Println("\n🔧 Middleware Configuration:")
	middlewares := k.ListMiddlewares()
	for _, middleware := range middlewares {
		fmt.Printf("   ✓ %s\n", middleware)
	}

	fmt.Println("\n🧪 Testing Middleware System")
	fmt.Println("============================")

	ctx := context.Background()
	sessionID := k.NewSession()

	// Test 1: Request without authentication (should fail)
	fmt.Println("\n🔐 Test 1: Request without authentication")
	testWithAuth(ctx, k, sessionID, "", "What's the weather in Tokyo?")

	// Test 2: Request with valid authentication (should succeed)
	fmt.Println("\n✅ Test 2: Request with valid authentication")
	testWithAuth(ctx, k, sessionID, "demo_token_123", "What's the weather in Tokyo?")

	// Test 3: Request with admin token (should succeed with admin access)
	fmt.Println("\n👑 Test 3: Request with admin token")
	testWithAuth(ctx, k, sessionID, "admin_token_456", "Calculate 25 * 8")

	// Test 4: Rate limiting test (multiple requests)
	fmt.Println("\n⏱️  Test 4: Rate limiting test")
	testRateLimiting(ctx, k, sessionID, "demo_token_123")

	// Test 5: Parameter validation test
	fmt.Println("\n🔍 Test 5: Parameter validation test")
	testWithAuth(ctx, k, sessionID, "demo_token_123", "Calculate something without proper parameters")

	// Test 6: Custom middleware demonstration
	fmt.Println("\n🎨 Test 6: Custom middleware")
	registerCustomMiddleware(k)
	testWithAuth(ctx, k, sessionID, "demo_token_123", "Add a todo: 'Test custom middleware'")

	// Display middleware statistics
	displayMiddlewareStats(k)

	fmt.Println("\n🎉 Middleware System Demo Completed!")
	fmt.Println("✨ Key Features Demonstrated:")
	fmt.Println("   - Authentication & Authorization")
	fmt.Println("   - Rate Limiting (Global & Intent-specific)")
	fmt.Println("   - Parameter Validation")
	fmt.Println("   - Request Logging & Timing")
	fmt.Println("   - Error Handling & Transformation")
	fmt.Println("   - Custom Middleware Registration")
	fmt.Println("   - Middleware Execution Statistics")
}

func testWithAuth(ctx context.Context, k *kattie.Kattie, sessionID, authToken, message string) {
	fmt.Printf("👤 User: %s\n", message)
	if authToken != "" {
		fmt.Printf("🔑 Auth Token: %s\n", authToken[:12]+"...")
	} else {
		fmt.Printf("🔑 Auth Token: None\n")
	}

	// Create a context with auth token
	testCtx := context.WithValue(ctx, "auth_token", authToken)

	response, err := k.Chat(testCtx, sessionID, kattie.UserMessage{
		Content:  message,
		Username: "test_user",
	}, kattie.ChatOptions{
		Temperature: 0.7,
		MaxTokens:   300,
	})

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("🤖 Assistant: %s\n", response.Content)

	// Show tool calls if any
	if len(response.ToolCalls) > 0 {
		fmt.Printf("🔧 Tools Used: %d\n", len(response.ToolCalls))
		for i, toolCall := range response.ToolCalls {
			fmt.Printf("   %d. %s\n", i+1, toolCall.Function.Name)
		}
	}
}

func testRateLimiting(ctx context.Context, k *kattie.Kattie, sessionID, authToken string) {
	fmt.Println("Making multiple requests to test rate limiting...")

	for i := 1; i <= 12; i++ { // Exceed the 10 requests/minute limit
		fmt.Printf("Request %d: ", i)

		testCtx := context.WithValue(ctx, "auth_token", authToken)
		_, err := k.Chat(testCtx, sessionID, kattie.UserMessage{
			Content:  fmt.Sprintf("Calculate %d + %d", i, i),
			Username: "test_user",
		})

		if err != nil {
			fmt.Printf("❌ Rate limited - %v\n", err)
			break
		} else {
			fmt.Printf("✅ Success\n")
		}

		time.Sleep(100 * time.Millisecond) // Small delay between requests
	}
}

func registerCustomMiddleware(k *kattie.Kattie) {
	// Register a custom middleware that adds request tracking
	customMiddleware := &CustomTrackingMiddleware{
		requestCount: make(map[string]int),
	}

	err := k.RegisterMiddleware(customMiddleware, kattie.MiddlewareConfig{
		Name:        "custom_tracking",
		Type:        kattie.MiddlewareTypeGlobal,
		Priority:    300, // Run after built-in middlewares
		Description: "Custom middleware for request tracking",
		Author:      "Kattie Demo",
		Version:     "1.0.0",
		Tags:        []string{"custom", "tracking", "analytics"},
	})

	if err != nil {
		fmt.Printf("❌ Failed to register custom middleware: %v\n", err)
	} else {
		fmt.Println("✅ Custom tracking middleware registered")
	}
}

func displayMiddlewareStats(k *kattie.Kattie) {
	fmt.Println("\n📊 Middleware Execution Statistics")
	fmt.Println("==================================")

	stats := k.GetMiddlewareStats()
	if len(stats) == 0 {
		fmt.Println("No middleware statistics available yet")
		return
	}

	for name, stat := range stats {
		fmt.Printf("🔧 %s:\n", name)
		fmt.Printf("   Total Executions: %d\n", stat.TotalExecutions)
		fmt.Printf("   Success Rate: %.1f%%\n", float64(stat.SuccessCount)/float64(stat.TotalExecutions)*100)
		fmt.Printf("   Average Time: %v\n", stat.AverageTime)
		if !stat.LastExecution.IsZero() {
			fmt.Printf("   Last Execution: %s\n", stat.LastExecution.Format("15:04:05"))
		}
		fmt.Println()
	}
}

// CustomTrackingMiddleware demonstrates how to create custom middleware
type CustomTrackingMiddleware struct {
	requestCount map[string]int
}

func (c *CustomTrackingMiddleware) Name() string {
	return "custom_tracking"
}

func (c *CustomTrackingMiddleware) Priority() int {
	return 300
}

func (c *CustomTrackingMiddleware) Process(ctx *kattie.MiddlewareContext) error {
	// Track requests per user
	if ctx.UserID != "" {
		c.requestCount[ctx.UserID]++
		ctx.SetMetadata("user_request_count", c.requestCount[ctx.UserID])
	}

	// Add custom header
	ctx.SetMetadata("custom_tracking", "enabled")
	ctx.SetData("request_tracked", true)

	// Log custom information
	fmt.Printf("🎯 Custom Middleware: Tracking request for user %s (count: %d)\n",
		ctx.UserID, c.requestCount[ctx.UserID])

	return nil
}
