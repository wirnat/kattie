package main

import (
	"fmt"
	"log"
	"time"

	"github.com/wirnat/kattie"
)

func main() {
	fmt.Println("🐛 Kattie Simple Debug Demo")
	fmt.Println("===============================")

	// Initialize with debug system enabled
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
			DB:      0,
		},
		Session: kattie.SessionConfig{
			TTL:         24 * time.Hour,
			MaxMessages: 100,
		},
		Usage:      kattie.DefaultUsageConfig(),
		Intent:     kattie.DefaultIntentConfig(),
		Middleware: kattie.DefaultMiddlewareConfig(),
		Security:   kattie.DefaultSecurityConfig(),
		Debug: kattie.DebugConfig{
			Enabled:       true,
			WebPort:       8080,
			WebHost:       "localhost",
			EnableWebUI:   true,
			EnableTracing: true,

			// Development settings
			MaxTraceEvents: 500,
			TraceRetention: 2 * time.Hour,
			RedisPrefix:    "kattie:debug:simple:",

			// Security (disabled for simplicity)
			EnableAuth:         false,
			AllowedIPs:         []string{"127.0.0.1", "::1"},
			MaxConcurrentConns: 50,
			EnableCompression:  true,
		},
	}

	// Initialize Kattie with debug system
	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to initialize Kattie: %v", err)
	}

	fmt.Printf("✅ Kattie initialized with Debug System\n")
	fmt.Printf("🐛 Debug System Status: %v\n", k.IsDebugSystemEnabled())
	fmt.Printf("🌐 Debug Web UI: %s\n", k.GetDebugURL())
	fmt.Printf("🏃 Debug UI Running: %v\n\n", k.IsDebugUIRunning())

	if k.IsDebugUIRunning() {
		fmt.Printf("🎯 Open your browser and visit: %s\n", k.GetDebugURL())
		fmt.Printf("   📊 Overview tab: Real-time metrics and system stats\n")
		fmt.Printf("   💬 Chat Trace tab: Live chat flow monitoring\n")
		fmt.Printf("   🔧 Intents tab: Intent execution tracking\n")
		fmt.Printf("   ⚙️  Middleware tab: Middleware chain monitoring\n")
		fmt.Printf("   🛡️  Security tab: Security events and threats\n")
		fmt.Printf("   🖥️  Providers tab: LLM provider performance\n")
		fmt.Printf("   📋 Events tab: All system events log\n\n")
	}

	// Demo basic debug features
	demonstrateDebugFeatures(k)

	// Demo custom events
	demonstrateCustomEvents(k)

	// Demo metrics collection
	demonstrateMetricsCollection(k)

	// Keep server running
	fmt.Printf("\n🎯 Debug Demo completed!\n")
	fmt.Printf("💡 The debug web UI is still running at: %s\n", k.GetDebugURL())
	fmt.Printf("🔄 System will continue generating events...\n")
	fmt.Printf("⏹️  Press Ctrl+C to stop\n\n")

	// Generate some activity for demo
	generateDemoActivity(k)
}

// demonstrateDebugFeatures shows basic debug system features
func demonstrateDebugFeatures(k *kattie.Kattie) {
	fmt.Println("📊 DEMO: Debug System Features")
	fmt.Println("----------------------------------------")

	// Check debug system status
	fmt.Printf("🔍 Debug System Enabled: %v\n", k.IsDebugSystemEnabled())
	fmt.Printf("🔍 Debug UI Running: %v\n", k.IsDebugUIRunning())
	fmt.Printf("🔍 Debug URL: %s\n", k.GetDebugURL())

	// Get current debug metrics
	metrics := k.GetDebugMetrics()
	fmt.Printf("📈 Current Metrics:\n")
	fmt.Printf("   • Start Time: %s\n", metrics.StartTime.Format("15:04:05"))
	fmt.Printf("   • Total Requests: %d\n", metrics.TotalRequests)
	fmt.Printf("   • Active Sessions: %d\n", metrics.ActiveSessions)
	fmt.Printf("   • Security Events: %d\n", metrics.SecurityEvents)
	fmt.Printf("   • Memory Usage: %s\n", formatBytes(metrics.MemoryUsage))

	// Get recent debug events
	events := k.GetDebugEvents(5)
	fmt.Printf("📋 Recent Events (%d):\n", len(events))
	for i, event := range events {
		fmt.Printf("   %d. [%s] %s: %s\n", i+1, event.Type, event.Category, event.Message)
	}

	fmt.Println()
}

// demonstrateCustomEvents shows how to log custom debug events
func demonstrateCustomEvents(k *kattie.Kattie) {
	fmt.Println("🎯 DEMO: Custom Debug Events")
	fmt.Println("----------------------------------------")

	// Log various custom events
	k.LogDebugEvent("demo", "test", "Demo system starting", map[string]interface{}{
		"demo_version": "1.0.0",
		"features":     []string{"logging", "metrics", "tracing"},
	})

	k.LogDebugEvent("user", "action", "User performed action", map[string]interface{}{
		"user_id":   "demo_user",
		"action":    "view_dashboard",
		"timestamp": time.Now().Unix(),
	})

	k.LogDebugEvent("system", "health", "System health check", map[string]interface{}{
		"cpu_usage":    "45%",
		"memory_usage": "512MB",
		"status":       "healthy",
	})

	k.LogDebugEvent("api", "request", "API request processed", map[string]interface{}{
		"endpoint":      "/api/demo",
		"method":        "GET",
		"status_code":   200,
		"response_time": "150ms",
	})

	fmt.Printf("✅ Logged 4 custom debug events\n")
	fmt.Printf("🔍 Check the Events tab in the debug UI to see them\n")
	fmt.Println()
}

// demonstrateMetricsCollection shows real-time metrics
func demonstrateMetricsCollection(k *kattie.Kattie) {
	fmt.Println("📊 DEMO: Real-time Metrics Collection")
	fmt.Println("----------------------------------------")

	// Simulate some activity and show metrics updates
	for i := 1; i <= 3; i++ {
		fmt.Printf("📈 Metrics Collection Round %d:\n", i)

		// Log some events to generate metrics
		k.LogDebugEvent("metrics", "collection", fmt.Sprintf("Metrics round %d", i), map[string]interface{}{
			"round": i,
			"time":  time.Now().Format("15:04:05"),
		})

		// Get updated metrics
		metrics := k.GetDebugMetrics()
		fmt.Printf("   • Uptime: %s\n", time.Since(metrics.StartTime).Round(time.Second))
		fmt.Printf("   • Total Requests: %d\n", metrics.TotalRequests)
		fmt.Printf("   • Last Updated: %s\n", metrics.LastUpdated.Format("15:04:05"))

		if i < 3 {
			time.Sleep(2 * time.Second)
		}
	}

	fmt.Printf("✅ Metrics collection demonstration completed\n")
	fmt.Printf("📊 Real-time metrics are visible in the debug UI Overview tab\n")
	fmt.Println()
}

// generateDemoActivity generates continuous demo activity
func generateDemoActivity(k *kattie.Kattie) {
	eventTypes := []struct {
		Type     string
		Category string
		Message  string
	}{
		{"chat", "message", "User sent message"},
		{"intent", "execution", "Intent executed successfully"},
		{"middleware", "processing", "Middleware chain executed"},
		{"security", "check", "Security validation passed"},
		{"provider", "api", "LLM provider API call"},
		{"usage", "tracking", "Token usage tracked"},
		{"system", "health", "System health check"},
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	eventCount := 0
	for range ticker.C {
		eventCount++

		// Select random event type
		eventType := eventTypes[eventCount%len(eventTypes)]

		// Log demo event
		k.LogDebugEvent(eventType.Type, eventType.Category,
			fmt.Sprintf("%s #%d", eventType.Message, eventCount),
			map[string]interface{}{
				"demo_event": true,
				"count":      eventCount,
				"timestamp":  time.Now().Unix(),
				"simulated":  true,
			})

		fmt.Printf("🔄 Generated demo event #%d: %s\n", eventCount, eventType.Message)

		// Stop after 20 events to avoid infinite loop in demo
		if eventCount >= 20 {
			fmt.Printf("🛑 Demo activity completed (20 events generated)\n")
			fmt.Printf("🌐 Debug UI is still running at: %s\n", k.GetDebugURL())
			break
		}
	}
}

// formatBytes formats bytes to human readable format
func formatBytes(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
