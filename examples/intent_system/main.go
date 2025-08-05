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
	fmt.Println("🚀 Kattie Intent System Demo")
	fmt.Println("============================")

	// Check for API keys
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	openrouterKey := os.Getenv("OPENROUTER_API_KEY")

	if deepseekKey == "" && openrouterKey == "" {
		fmt.Println("⚠️  No API keys found. Please set DEEPSEEK_API_KEY or OPENROUTER_API_KEY")
		fmt.Println("   This demo requires LLM providers to test tool calling functionality.")
		return
	}

	// Configure Kattie with intent system enabled
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
			DB:      0,
		},
		Session: kattie.SessionConfig{
			TTL:         2 * time.Hour,
			MaxMessages: 100,
		},
		Usage: kattie.DefaultUsageConfig(),
		Intent: kattie.IntentConfig{
			Enabled:                true,
			MaxExecutionTime:       30 * time.Second,
			AllowParallelExecution: true,
			LogExecutions:          true,
			EnableValidation:       true,
			TrackExecutions:        true,
			EnableDebugMode:        true,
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

	// Register custom intents
	fmt.Println("\n📝 Registering Custom Intents...")

	// Register weather intent
	weatherIntent := &intents.WeatherIntent{}
	err = k.RegisterIntent(weatherIntent,
		kattie.WithCategory("information"),
		kattie.WithAuthor("Kattie Demo"),
		kattie.WithTags("weather", "location", "information"),
		kattie.WithExamples(
			kattie.IntentExample{
				Description: "Get weather for New York",
				Parameters: map[string]interface{}{
					"location": "New York",
					"unit":     "celsius",
				},
				ExpectedResult: "Current weather information for New York",
			},
		),
	)
	if err != nil {
		log.Fatalf("Failed to register weather intent: %v", err)
	}

	// Register calculator intent
	calcIntent := &intents.CalculatorIntent{}
	err = k.RegisterIntent(calcIntent,
		kattie.WithCategory("utility"),
		kattie.WithAuthor("Kattie Demo"),
		kattie.WithTags("math", "calculation", "utility"),
		kattie.WithExamples(
			kattie.IntentExample{
				Description: "Add two numbers",
				Parameters: map[string]interface{}{
					"operation": "add",
					"a":         10,
					"b":         5,
				},
				ExpectedResult: "15",
			},
		),
	)
	if err != nil {
		log.Fatalf("Failed to register calculator intent: %v", err)
	}

	// Register todo intent
	todoIntent := intents.NewTodoIntent()
	err = k.RegisterIntent(todoIntent,
		kattie.WithCategory("productivity"),
		kattie.WithAuthor("Kattie Demo"),
		kattie.WithTags("todo", "task", "productivity"),
		kattie.WithExamples(
			kattie.IntentExample{
				Description: "Add a new todo",
				Parameters: map[string]interface{}{
					"action":   "add",
					"title":    "Buy groceries",
					"priority": "medium",
				},
				ExpectedResult: "Todo added successfully",
			},
		),
	)
	if err != nil {
		log.Fatalf("Failed to register todo intent: %v", err)
	}

	fmt.Printf("✅ Registered %d intents successfully\n", len(k.ListIntents()))

	// Display registered intents
	fmt.Println("\n📋 Registered Intents:")
	for _, intentCode := range k.ListIntents() {
		if metadata, exists := k.GetIntentMetadata(intentCode); exists {
			fmt.Printf("   🔧 %s: %s (Category: %s)\n",
				intentCode, metadata.Description, metadata.Category)
		}
	}

	// Demo conversations with tool calling
	ctx := context.Background()
	sessionID := k.NewSession()

	fmt.Printf("\n💬 Starting Demo Conversation (Session: %s)\n", sessionID[:8]+"...")
	fmt.Println("=" + fmt.Sprintf("%50s", ""))

	// Demo 1: Weather inquiry
	fmt.Println("\n🌤️  Demo 1: Weather Inquiry")
	testConversation(ctx, k, sessionID, "What's the weather like in Tokyo? Please use Celsius.")

	// Demo 2: Mathematical calculation
	fmt.Println("\n🧮 Demo 2: Mathematical Calculation")
	testConversation(ctx, k, sessionID, "Can you calculate 15 multiplied by 7?")

	// Demo 3: Todo management
	fmt.Println("\n📝 Demo 3: Todo Management")
	testConversation(ctx, k, sessionID, "Please add a todo item: 'Prepare presentation for Monday meeting' with high priority")

	// Demo 4: Complex multi-step task
	fmt.Println("\n🔄 Demo 4: Complex Multi-step Task")
	testConversation(ctx, k, sessionID, "I need to plan a trip. First, check the weather in Paris. Then, add a todo to book flight tickets.")

	// Demo 5: List and manage todos
	fmt.Println("\n📋 Demo 5: List Todos")
	testConversation(ctx, k, sessionID, "Show me all my todos and then complete the first one")

	// Display intent execution statistics
	time.Sleep(1 * time.Second) // Brief pause for data to settle
	displayIntentStats(k)

	// Display execution history
	displayExecutionHistory(k)

	fmt.Println("\n🎉 Intent System Demo Completed!")
	fmt.Println("✨ Key Features Demonstrated:")
	fmt.Println("   - Custom intent registration with metadata")
	fmt.Println("   - Automatic tool call generation and execution")
	fmt.Println("   - Parameter validation and type safety")
	fmt.Println("   - Multi-intent conversations")
	fmt.Println("   - Intent execution tracking and analytics")
	fmt.Println("   - Error handling and response processing")
}

func testConversation(ctx context.Context, k *kattie.Kattie, sessionID, userMessage string) {
	fmt.Printf("👤 User: %s\n", userMessage)

	response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
		Content:  userMessage,
		Username: "demo_user",
	}, kattie.ChatOptions{
		Temperature: 0.7,
		MaxTokens:   500,
	})

	if err != nil {
		fmt.Printf("❌ Error: %v\n", err)
		return
	}

	fmt.Printf("🤖 Assistant: %s\n", response.Content)

	// Show tool calls if any were made
	if len(response.ToolCalls) > 0 {
		fmt.Printf("🔧 Tool Calls Made: %d\n", len(response.ToolCalls))
		for i, toolCall := range response.ToolCalls {
			fmt.Printf("   %d. %s (%s)\n", i+1, toolCall.Function.Name, toolCall.ID[:8]+"...")
		}
	}
}

func displayIntentStats(k *kattie.Kattie) {
	fmt.Println("\n📊 Intent Execution Statistics")
	fmt.Println("=============================")

	stats := k.GetIntentStats()
	if len(stats) == 0 {
		fmt.Println("No intent executions recorded yet")
		return
	}

	for intentCode, stat := range stats {
		stat.CalculateSuccessRate()
		fmt.Printf("🔧 %s:\n", intentCode)
		fmt.Printf("   Total Executions: %d\n", stat.TotalExecutions)
		fmt.Printf("   Success Rate: %.1f%%\n", stat.SuccessRate)
		fmt.Printf("   Avg Execution Time: %v\n", stat.AverageExecutionTime)
		fmt.Printf("   Last Execution: %s\n", stat.LastExecution.Format("15:04:05"))
		fmt.Println()
	}
}

func displayExecutionHistory(k *kattie.Kattie) {
	fmt.Println("\n📋 Recent Intent Executions")
	fmt.Println("===========================")

	executions := k.GetIntentExecutionHistory(10)
	if len(executions) == 0 {
		fmt.Println("No executions found")
		return
	}

	for i, execution := range executions {
		status := "✅"
		if !execution.Success {
			status = "❌"
		}

		fmt.Printf("%d. %s %s (%v) - %s\n",
			i+1,
			status,
			execution.IntentCode,
			execution.ExecutionTime.Round(time.Millisecond),
			execution.Timestamp.Format("15:04:05"))

		if !execution.Success && execution.ErrorMessage != "" {
			fmt.Printf("   Error: %s\n", execution.ErrorMessage)
		}

		if execution.Response != nil && execution.Response.Message != "" {
			msg := execution.Response.Message
			if len(msg) > 80 {
				msg = msg[:77] + "..."
			}
			fmt.Printf("   Result: %s\n", msg)
		}
		fmt.Println()
	}
}
