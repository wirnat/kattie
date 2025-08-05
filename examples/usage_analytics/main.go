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

func main() {
	fmt.Println("📊 Kattie Usage Analytics Helper")
	fmt.Println("================================")

	// Simple setup with usage tracking
	config := kattie.Config{
		Redis: kattie.RedisConfig{Address: "localhost:6379"},
		Usage: kattie.DefaultUsageConfig(),
	}

	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to create Kattie: %v", err)
	}

	// Check if we have API keys for real demo
	deepseekKey := os.Getenv("DEEPSEEK_API_KEY")
	openrouterKey := os.Getenv("OPENROUTER_API_KEY")

	if deepseekKey != "" {
		k.AddQuickProvider(kattie.QuickProviderConfig{
			Type:     kattie.ProviderTypeDeepSeek,
			APIKey:   deepseekKey,
			Priority: 1,
		})
		fmt.Println("✅ DeepSeek provider added")
	}

	if openrouterKey != "" {
		k.AddQuickProvider(kattie.QuickProviderConfig{
			Type:     kattie.ProviderTypeOpenRouter,
			APIKey:   openrouterKey,
			Priority: 2,
		})
		fmt.Println("✅ OpenRouter provider added")
	}

	if deepseekKey == "" && openrouterKey == "" {
		fmt.Println("⚠️  No API keys found. Usage analytics will work with existing data.")
		fmt.Println("   Set DEEPSEEK_API_KEY or OPENROUTER_API_KEY to generate new usage data.")
	}

	ctx := context.Background()

	// Analytics Menu
	for {
		showMenu()
		choice := getUserInput("\nEnter your choice (1-8, or 'q' to quit): ")

		switch strings.TrimSpace(choice) {
		case "1":
			showTodayUsage(k, ctx)
		case "2":
			showWeeklyUsage(k, ctx)
		case "3":
			showMonthlyUsage(k, ctx)
		case "4":
			showProviderComparison(k, ctx)
		case "5":
			showCostAnalysis(k, ctx)
		case "6":
			exportUsageData(k, ctx)
		case "7":
			showSessionAnalytics(k, ctx)
		case "8":
			runTestConversation(k, ctx)
		case "q", "Q", "quit", "exit":
			fmt.Println("👋 Goodbye!")
			return
		default:
			fmt.Println("❌ Invalid choice. Please try again.")
		}

		fmt.Println("\n" + strings.Repeat("=", 50))
	}
}

func showMenu() {
	fmt.Println("\n📋 Available Analytics:")
	fmt.Println("1. 📅 Today's Usage")
	fmt.Println("2. 📊 Weekly Usage")
	fmt.Println("3. 📈 Monthly Usage")
	fmt.Println("4. 🔧 Provider Comparison")
	fmt.Println("5. 💰 Cost Analysis")
	fmt.Println("6. 📤 Export Usage Data")
	fmt.Println("7. 🔍 Session Analytics")
	fmt.Println("8. 🧪 Run Test Conversation")
}

func showTodayUsage(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n📅 Today's Usage Summary")
	fmt.Println("=======================")

	usage, err := k.GetTodayUsage(ctx)
	if err != nil {
		fmt.Printf("❌ Error getting today's usage: %v\n", err)
		return
	}

	displayPeriodUsage("Today", usage)
}

func showWeeklyUsage(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n📊 This Week's Usage Summary")
	fmt.Println("============================")

	usage, err := k.GetThisWeekUsage(ctx)
	if err != nil {
		fmt.Printf("❌ Error getting weekly usage: %v\n", err)
		return
	}

	displayPeriodUsage("This Week", usage)
}

func showMonthlyUsage(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n📈 This Month's Usage Summary")
	fmt.Println("=============================")

	usage, err := k.GetThisMonthUsage(ctx)
	if err != nil {
		fmt.Printf("❌ Error getting monthly usage: %v\n", err)
		return
	}

	displayPeriodUsage("This Month", usage)
}

func displayPeriodUsage(periodName string, usage *kattie.PeriodUsage) {
	fmt.Printf("📊 %s (%s):\n", periodName, usage.Period)
	fmt.Printf("   Total Tokens: %s\n", formatNumber(usage.TotalTokens))
	fmt.Printf("   Input Tokens: %s\n", formatNumber(usage.InputTokens))
	fmt.Printf("   Output Tokens: %s\n", formatNumber(usage.OutputTokens))
	fmt.Printf("   Total Requests: %s\n", formatNumber(usage.RequestCount))
	fmt.Printf("   Active Sessions: %s\n", formatNumber(usage.SessionCount))
	fmt.Printf("   Total Cost: $%.4f\n", usage.TotalCost)

	if usage.TotalTokens > 0 {
		costPerToken := usage.TotalCost / float64(usage.TotalTokens)
		fmt.Printf("   Cost per Token: $%.8f\n", costPerToken)
	}

	if usage.RequestCount > 0 {
		avgTokensPerReq := float64(usage.TotalTokens) / float64(usage.RequestCount)
		fmt.Printf("   Avg Tokens/Request: %.1f\n", avgTokensPerReq)
	}

	if len(usage.ProviderUsage) > 0 {
		fmt.Printf("\n🔧 Provider Breakdown:\n")
		for providerKey, providerUsage := range usage.ProviderUsage {
			fmt.Printf("   %s:\n", providerKey)
			fmt.Printf("     Tokens: %s (%.1f%%)\n",
				formatNumber(providerUsage.TotalTokens),
				float64(providerUsage.TotalTokens)/float64(usage.TotalTokens)*100)
			fmt.Printf("     Cost: $%.4f\n", providerUsage.TotalCost)
			fmt.Printf("     Requests: %d\n", providerUsage.RequestCount)
			if providerUsage.AvgResponseMs > 0 {
				fmt.Printf("     Avg Response Time: %.1fms\n", providerUsage.AvgResponseMs)
			}
		}
	}
}

func showProviderComparison(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n🔧 Provider Performance Comparison")
	fmt.Println("==================================")

	summary, err := k.GetUsageSummary(ctx)
	if err != nil {
		fmt.Printf("❌ Error getting usage summary: %v\n", err)
		return
	}

	if len(summary.ProviderBreakdown) == 0 {
		fmt.Println("📊 No provider usage data available")
		return
	}

	fmt.Printf("%-30s %-12s %-12s %-12s %-12s\n",
		"Provider", "Tokens", "Cost", "Requests", "Avg Speed")
	fmt.Println(strings.Repeat("-", 80))

	for providerKey, usage := range summary.ProviderBreakdown {
		speedStr := "N/A"
		if usage.AvgResponseMs > 0 {
			speedStr = fmt.Sprintf("%.1fms", usage.AvgResponseMs)
		}

		fmt.Printf("%-30s %-12s $%-11.4f %-12d %-12s\n",
			providerKey,
			formatNumber(usage.TotalTokens),
			usage.TotalCost,
			usage.RequestCount,
			speedStr)
	}

	// Calculate efficiency metrics
	fmt.Println("\n📈 Efficiency Metrics:")
	for providerKey, usage := range summary.ProviderBreakdown {
		if usage.TotalCost > 0 {
			tokensPerDollar := float64(usage.TotalTokens) / usage.TotalCost
			fmt.Printf("   %s: %.0f tokens/$1\n", providerKey, tokensPerDollar)
		}
	}
}

func showCostAnalysis(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n💰 Cost Analysis")
	fmt.Println("================")

	// Get current cost rates
	rates, err := k.GetCostRates()
	if err != nil {
		fmt.Printf("❌ Error getting cost rates: %v\n", err)
		return
	}

	fmt.Println("📋 Current Cost Rates:")
	fmt.Printf("%-35s %-15s %-15s\n", "Provider:Model", "Input/1K", "Output/1K")
	fmt.Println(strings.Repeat("-", 70))

	for providerModel, rate := range rates {
		fmt.Printf("%-35s $%-14.6f $%-14.6f\n",
			providerModel, rate.InputCostPer1K, rate.OutputCostPer1K)
	}

	// Cost projection
	fmt.Println("\n📊 Cost Projections (based on current usage):")
	if todayUsage, err := k.GetTodayUsage(ctx); err == nil && todayUsage.TotalCost > 0 {
		dailyCost := todayUsage.TotalCost
		weeklyCost := dailyCost * 7
		monthlyCost := dailyCost * 30

		fmt.Printf("   Daily: $%.4f\n", dailyCost)
		fmt.Printf("   Weekly: $%.4f\n", weeklyCost)
		fmt.Printf("   Monthly: $%.4f\n", monthlyCost)
		fmt.Printf("   Annual: $%.2f\n", monthlyCost*12)
	} else {
		fmt.Println("   No usage data available for projections")
	}
}

func exportUsageData(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n📤 Export Usage Data")
	fmt.Println("===================")

	// Export options
	fmt.Println("Export formats:")
	fmt.Println("1. JSON")
	fmt.Println("2. CSV")

	format := getUserInput("Choose format (1-2): ")
	var exportFormat string
	switch format {
	case "1":
		exportFormat = "json"
	case "2":
		exportFormat = "csv"
	default:
		fmt.Println("❌ Invalid format")
		return
	}

	// Date range
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -7) // Last 7 days

	data, err := k.ExportUsageData(ctx, exportFormat, kattie.PeriodTypeDaily, startDate, endDate)
	if err != nil {
		fmt.Printf("❌ Export failed: %v\n", err)
		return
	}

	filename := fmt.Sprintf("kattie_usage_%s.%s",
		time.Now().Format("20060102"), exportFormat)

	if err := os.WriteFile(filename, data, 0644); err != nil {
		fmt.Printf("❌ Failed to write file: %v\n", err)
		return
	}

	fmt.Printf("✅ Usage data exported to: %s\n", filename)
	fmt.Printf("📊 Data size: %d bytes\n", len(data))
}

func showSessionAnalytics(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n🔍 Session Analytics")
	fmt.Println("===================")

	summary, err := k.GetUsageSummary(ctx)
	if err != nil {
		fmt.Printf("❌ Error getting usage summary: %v\n", err)
		return
	}

	fmt.Printf("📊 Recent Sessions: %d\n", len(summary.RecentSessions))

	if len(summary.RecentSessions) == 0 {
		fmt.Println("No active sessions found")
		return
	}

	// Show details for first few sessions
	maxSessions := 5
	if len(summary.RecentSessions) < maxSessions {
		maxSessions = len(summary.RecentSessions)
	}

	for i := 0; i < maxSessions; i++ {
		sessionID := summary.RecentSessions[i]
		fmt.Printf("\n📝 Session %d: %s\n", i+1, sessionID[:8]+"...")

		if sessionUsage, err := k.GetSessionUsage(ctx, sessionID); err == nil {
			fmt.Printf("   Tokens: %d\n", sessionUsage.TotalTokens)
			fmt.Printf("   Cost: $%.4f\n", sessionUsage.TotalCost)
			fmt.Printf("   Requests: %d\n", sessionUsage.RequestCount)
			fmt.Printf("   Duration: %v\n",
				sessionUsage.LastRequest.Sub(sessionUsage.FirstRequest).Round(time.Second))

			if len(sessionUsage.ProviderUsage) > 0 {
				fmt.Printf("   Providers: ")
				providers := make([]string, 0, len(sessionUsage.ProviderUsage))
				for provider := range sessionUsage.ProviderUsage {
					providers = append(providers, provider)
				}
				fmt.Printf("%s\n", strings.Join(providers, ", "))
			}
		}
	}

	if len(summary.RecentSessions) > maxSessions {
		fmt.Printf("\n... and %d more sessions\n", len(summary.RecentSessions)-maxSessions)
	}
}

func runTestConversation(k *kattie.Kattie, ctx context.Context) {
	fmt.Println("\n🧪 Run Test Conversation")
	fmt.Println("========================")

	if len(k.ListProviders()) == 0 {
		fmt.Println("❌ No providers configured. Please set API keys.")
		return
	}

	sessionID := k.NewSession()
	fmt.Printf("📝 Created test session: %s\n", sessionID[:8]+"...")

	testMessages := []string{
		"Hello! Can you help me test usage tracking?",
		"What's the current time?",
		"Thank you for the test!",
	}

	for i, message := range testMessages {
		fmt.Printf("\n💬 Message %d: %s\n", i+1, message)

		response, err := k.Chat(ctx, sessionID, kattie.UserMessage{
			Content:  message,
			Username: "test_user",
		}, kattie.ChatOptions{
			Temperature: 0.7,
			MaxTokens:   100,
		})

		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("🤖 Response: %s\n", truncateString(response.Content, 150))
	}

	// Show session usage after test
	if sessionUsage, err := k.GetSessionUsage(ctx, sessionID); err == nil {
		fmt.Printf("\n📊 Test Session Results:\n")
		fmt.Printf("   Total Tokens: %d\n", sessionUsage.TotalTokens)
		fmt.Printf("   Total Cost: $%.4f\n", sessionUsage.TotalCost)
		fmt.Printf("   Requests: %d\n", sessionUsage.RequestCount)

		if len(sessionUsage.ProviderUsage) > 0 {
			fmt.Printf("   Provider used: ")
			for provider := range sessionUsage.ProviderUsage {
				fmt.Printf("%s ", provider)
			}
			fmt.Println()
		}
	}
}

// Helper functions
func getUserInput(prompt string) string {
	fmt.Print(prompt)
	var input string
	fmt.Scanln(&input)
	return input
}

func formatNumber(n int) string {
	str := fmt.Sprintf("%d", n)
	if len(str) <= 3 {
		return str
	}

	// Add commas for thousands
	var result strings.Builder
	for i, char := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result.WriteString(",")
		}
		result.WriteRune(char)
	}
	return result.String()
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
