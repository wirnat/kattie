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
	fmt.Println("🚀 Kattie Usage Tracking & Analytics Demo")
	fmt.Println("==========================================")

	// Check if we have API keys
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	openrouterKey := os.Getenv("OPENROUTER_API_KEY")

	if deepseekKey == "" && openrouterKey == "" {
		fmt.Println("⚠️  No API keys found. Set DEEPSEEK_API_KEY or OPENROUTER_API_KEY for real tracking.")
		fmt.Println("   Running demo with mock providers...")
		runMockDemo()
		return
	}

	// Real API demo
	fmt.Println("🎯 Running Real API Demo with Usage Tracking")
	runRealDemo(deepseekKey, openrouterKey)
}

func runRealDemo(deepseekKey, openrouterKey string) {
	// Configure Kattie with usage tracking enabled
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
			DB:      0,
		},
		Session: kattie.SessionConfig{
			TTL:         1 * time.Hour,
			MaxMessages: 50,
		},
		Usage: kattie.UsageConfig{
			Enabled:               true,
			TrackSessions:         true,
			TrackPeriods:          true,
			EnabledPeriods:        []kattie.PeriodType{kattie.PeriodTypeDaily, kattie.PeriodTypeWeekly, kattie.PeriodTypeMonthly},
			EnableCostCalculation: true,
			CostAlertThreshold:    1.0, // Alert at $1 for demo
			MaxRequestHistory:     20,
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
	}

	if openrouterKey != "" {
		k.AddQuickProvider(kattie.QuickProviderConfig{
			Type:     kattie.ProviderTypeOpenRouter,
			APIKey:   openrouterKey,
			Model:    "anthropic/claude-3.5-sonnet",
			Priority: 2,
			Timeout:  60 * time.Second,
		})
	}

	fmt.Printf("✅ Kattie configured with usage tracking enabled\n")
	fmt.Printf("📊 Tracking: Sessions=%v, Periods=%v, Cost Calculation=%v\n\n",
		config.Usage.TrackSessions,
		config.Usage.TrackPeriods,
		config.Usage.EnableCostCalculation)

	ctx := context.Background()

	// Demo 1: Multiple conversations with usage tracking
	fmt.Println("📝 Demo 1: Multiple Conversations with Real-time Tracking")
	fmt.Println("========================================================")

	sessions := []string{
		k.NewSession(),
		k.NewSession(),
		k.NewSession(),
	}

	conversations := [][]string{
		{"Hello! Can you explain what machine learning is?", "What are the main types of ML algorithms?"},
		{"Write a simple Python function to reverse a string", "Now optimize it for performance"},
		{"What's the weather like today?", "Tell me about climate change"},
	}

	for i, sessionID := range sessions {
		fmt.Printf("\n💬 Session %d (%s)\n", i+1, sessionID[:8]+"...")
		for _, message := range conversations[i] {
			fmt.Printf("  User: %s\n", message)

			response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
				Content:  message,
				Username: fmt.Sprintf("user_%d", i+1),
			}, kattie.ChatOptions{
				Temperature: 0.7,
				MaxTokens:   200,
			})

			if err != nil {
				fmt.Printf("  ❌ Error: %v\n", err)
				continue
			}

			fmt.Printf("  🤖 Assistant: %s\n", truncateString(response.Content, 100))

			// Show usage for this session
			if sessionUsage, err := k.GetSessionUsage(ctx, sessionID); err == nil {
				fmt.Printf("  📊 Session Usage: %d tokens, $%.4f cost, %d requests\n",
					sessionUsage.TotalTokens,
					sessionUsage.TotalCost,
					sessionUsage.RequestCount)
			}
		}
	}

	// Demo 2: Usage Analytics
	time.Sleep(1 * time.Second) // Brief pause for data to settle
	fmt.Println("\n📈 Demo 2: Usage Analytics & Insights")
	fmt.Println("====================================")

	// Get usage summary
	if summary, err := k.GetUsageSummary(ctx); err == nil {
		displayUsageSummary(summary)
	}

	// Demo 3: Period-based Analytics
	fmt.Println("\n📅 Demo 3: Period-based Usage Reports")
	fmt.Println("====================================")

	// Today's usage
	if todayUsage, err := k.GetTodayUsage(ctx); err == nil {
		fmt.Printf("📊 Today's Usage:\n")
		fmt.Printf("   Total Tokens: %d\n", todayUsage.TotalTokens)
		fmt.Printf("   Total Cost: $%.4f\n", todayUsage.TotalCost)
		fmt.Printf("   Requests: %d\n", todayUsage.RequestCount)
		fmt.Printf("   Sessions: %d\n", todayUsage.SessionCount)

		fmt.Printf("\n🔧 Provider Breakdown:\n")
		for providerKey, usage := range todayUsage.ProviderUsage {
			fmt.Printf("   %s: %d tokens ($%.4f), avg %.1fms\n",
				providerKey,
				usage.TotalTokens,
				usage.TotalCost,
				usage.AvgResponseMs)
		}
	}

	// Demo 4: Cost Analysis
	fmt.Println("\n💰 Demo 4: Cost Analysis & Rates")
	fmt.Println("===============================")

	if rates, err := k.GetCostRates(); err == nil {
		fmt.Println("📋 Current Cost Rates:")
		for providerModel, rate := range rates {
			fmt.Printf("   %s:\n", providerModel)
			fmt.Printf("     Input: $%.6f per 1K tokens\n", rate.InputCostPer1K)
			fmt.Printf("     Output: $%.6f per 1K tokens\n", rate.OutputCostPer1K)
		}
	}

	// Demo 5: Data Export
	fmt.Println("\n📤 Demo 5: Usage Data Export")
	fmt.Println("===========================")

	// Export today's data as JSON
	startDate := time.Now().Truncate(24 * time.Hour)
	endDate := startDate.Add(24 * time.Hour)

	if jsonData, err := k.ExportUsageData(ctx, "json", kattie.PeriodTypeDaily, startDate, endDate); err == nil {
		fmt.Printf("📄 JSON Export (sample):\n%s\n", truncateString(string(jsonData), 300))
	}

	// Export as CSV
	if csvData, err := k.ExportUsageData(ctx, "csv", kattie.PeriodTypeDaily, startDate, endDate); err == nil {
		fmt.Printf("\n📊 CSV Export (sample):\n%s\n", truncateString(string(csvData), 200))
	}

	fmt.Println("\n✅ Usage Tracking Demo Completed!")
	fmt.Println("🔍 Check your Redis for persistent usage data")
}

func runMockDemo() {
	fmt.Println("\n🎭 Mock Demo (No API Keys)")
	fmt.Println("=========================")

	// Configure with mock setup (usage tracking still works)
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
		},
		Usage: kattie.DefaultUsageConfig(),
	}

	k, err := kattie.New(config)
	if err != nil {
		fmt.Printf("❌ Failed to create Kattie: %v\n", err)
		return
	}

	fmt.Printf("✅ Usage Tracking enabled: %v\n", k.IsUsageTrackingEnabled())
	fmt.Println("💡 Set API keys to see real usage tracking in action!")
}

func displayUsageSummary(summary *kattie.UsageSummary) {
	fmt.Printf("📊 Usage Summary (Generated: %s)\n", summary.GeneratedAt.Format("15:04:05"))

	if summary.Today != nil {
		fmt.Printf("📅 Today: %d tokens, $%.4f, %d requests\n",
			summary.Today.TotalTokens,
			summary.Today.TotalCost,
			summary.Today.RequestCount)
	}

	if summary.ThisWeek != nil {
		fmt.Printf("📅 This Week: %d tokens, $%.4f, %d requests\n",
			summary.ThisWeek.TotalTokens,
			summary.ThisWeek.TotalCost,
			summary.ThisWeek.RequestCount)
	}

	if summary.ThisMonth != nil {
		fmt.Printf("📅 This Month: %d tokens, $%.4f, %d requests\n",
			summary.ThisMonth.TotalTokens,
			summary.ThisMonth.TotalCost,
			summary.ThisMonth.RequestCount)
	}

	if len(summary.RecentSessions) > 0 {
		fmt.Printf("🔄 Recent Sessions: %d active\n", len(summary.RecentSessions))
	}

	if len(summary.ProviderBreakdown) > 0 {
		fmt.Printf("🔧 Provider Breakdown:\n")
		for provider, usage := range summary.ProviderBreakdown {
			fmt.Printf("   %s: %d tokens ($%.4f)\n", provider, usage.TotalTokens, usage.TotalCost)
		}
	}
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// Advanced Demo Functions

func demonstrateAdvancedAnalytics(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n🔬 Advanced Analytics Demo")
	fmt.Println("=========================")

	// Simulate some usage over time
	sessions := make([]string, 5)
	for i := range sessions {
		sessions[i] = k.NewSession()
	}

	// Different conversation patterns
	patterns := []struct {
		name     string
		messages []string
		options  kattie.ChatOptions
	}{
		{
			name:     "Quick Questions",
			messages: []string{"What's 2+2?", "Define AI", "Hello"},
			options:  kattie.ChatOptions{Temperature: 0.1, MaxTokens: 50},
		},
		{
			name:     "Deep Conversations",
			messages: []string{"Explain quantum physics in detail", "Write a comprehensive guide to machine learning"},
			options:  kattie.ChatOptions{Temperature: 0.7, MaxTokens: 1000},
		},
		{
			name:     "Code Generation",
			messages: []string{"Write a REST API in Go", "Create a React component", "Optimize this algorithm"},
			options:  kattie.ChatOptions{Temperature: 0.2, MaxTokens: 800},
		},
	}

	for i, pattern := range patterns {
		sessionID := sessions[i]
		fmt.Printf("\n🎯 Pattern: %s (Session: %s)\n", pattern.name, sessionID[:8]+"...")

		for _, message := range pattern.messages {
			response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
				Content:  message,
				Username: fmt.Sprintf("test_user_%d", i),
			}, pattern.options)

			if err != nil {
				fmt.Printf("   ❌ Error: %v\n", err)
				continue
			}

			fmt.Printf("   ✅ Response: %s\n", truncateString(response.Content, 80))
		}

		// Show session analytics
		if usage, err := k.GetSessionUsage(ctx, sessionID); err == nil {
			fmt.Printf("   📊 Session Stats: %d tokens, $%.4f, avg response time: %.1fms\n",
				usage.TotalTokens, usage.TotalCost, calculateAvgResponseTime(usage))
		}
	}

	// Generate analytics report
	time.Sleep(1 * time.Second)
	generateAnalyticsReport(k, ctx)
}

func calculateAvgResponseTime(usage *kattie.SessionUsage) float64 {
	if len(usage.RequestHistory) == 0 {
		return 0
	}

	total := int64(0)
	for _, req := range usage.RequestHistory {
		total += req.ResponseTimeMs
	}

	return float64(total) / float64(len(usage.RequestHistory))
}

func generateAnalyticsReport(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n📋 Analytics Report")
	fmt.Println("==================")

	if summary, err := k.GetUsageSummary(ctx); err == nil {
		// Cost efficiency analysis
		if summary.Today != nil && summary.Today.TotalTokens > 0 {
			costPerToken := summary.Today.TotalCost / float64(summary.Today.TotalTokens)
			fmt.Printf("💰 Cost Efficiency: $%.8f per token\n", costPerToken)
		}

		// Provider performance comparison
		fmt.Println("\n🏆 Provider Performance:")
		for provider, usage := range summary.ProviderBreakdown {
			efficiency := float64(usage.TotalTokens) / usage.TotalCost
			fmt.Printf("   %s: %.0f tokens/$1, avg %.1fms\n",
				provider, efficiency, usage.AvgResponseMs)
		}

		// Usage patterns
		if summary.Today != nil {
			avgTokensPerRequest := float64(summary.Today.TotalTokens) / float64(summary.Today.RequestCount)
			fmt.Printf("\n📈 Usage Patterns:\n")
			fmt.Printf("   Avg tokens/request: %.1f\n", avgTokensPerRequest)
			fmt.Printf("   Requests/session: %.1f\n",
				float64(summary.Today.RequestCount)/float64(summary.Today.SessionCount))
		}
	}
}
