package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/wirnat/kattie"
)

func main() {
	fmt.Println("🐛 Kattie Debug System - Comprehensive Demo")
	fmt.Println("============================================================")

	// Initialize with comprehensive debug configuration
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

			// Production-like settings
			MaxTraceEvents: 2000,
			TraceRetention: 24 * time.Hour,
			RedisPrefix:    "kattie:debug:demo:",

			// Security enabled for demo
			EnableAuth:         false, // Disabled for demo ease
			AllowedIPs:         []string{"127.0.0.1", "::1", "192.168.1.0/24"},
			MaxConcurrentConns: 100,
			EnableCompression:  true,
		},
	}

	// Initialize Kattie with full debug system
	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to initialize Kattie: %v", err)
	}

	fmt.Printf("✅ Kattie initialized with Full Debug System\n")
	fmt.Printf("🐛 Debug System Status: %v\n", k.IsDebugSystemEnabled())
	fmt.Printf("🌐 Debug Web UI: %s\n", k.GetDebugURL())
	fmt.Printf("🏃 Debug UI Running: %v\n\n", k.IsDebugUIRunning())

	if k.IsDebugUIRunning() {
		fmt.Printf("🎯 Debug Web UI is ready!\n")
		fmt.Printf("   🌐 URL: %s\n", k.GetDebugURL())
		fmt.Printf("   📊 Features: Real-time tracing, metrics, events, security monitoring\n")
		fmt.Printf("   🔄 Auto-refresh: Live updates via WebSocket\n\n")
	}

	// Demo 1: System Overview & Metrics
	demonstrateSystemOverview(k)

	// Demo 2: Chat Flow Tracing
	demonstrateChatTracing(k)

	// Demo 3: Intent Execution Monitoring
	demonstrateIntentMonitoring(k)

	// Demo 4: Middleware Chain Tracing
	demonstrateMiddlewareTracing(k)

	// Demo 5: Security Event Monitoring
	demonstrateSecurityMonitoring(k)

	// Demo 6: Provider Performance Tracking
	demonstrateProviderTracking(k)

	// Demo 7: Real-time Event Stream
	demonstrateRealTimeEvents(k)

	// Demo 8: Debug Trace Integration
	demonstrateDebugTraceIntegration(k)

	fmt.Println("\n🎯 Comprehensive Debug Demo completed!")
	fmt.Printf("🌐 Debug UI is still running at: %s\n", k.GetDebugURL())
	fmt.Printf("📊 All demo data is visible in the web interface\n")

	// Keep generating activity
	fmt.Printf("\n🔄 Generating continuous activity for monitoring...\n")
	fmt.Printf("⏹️  Press Ctrl+C to stop\n\n")
	generateContinuousActivity(k)
}

// demonstrateSystemOverview shows system overview and metrics
func demonstrateSystemOverview(k *kattie.Kattie) {
	fmt.Println("📊 DEMO 1: System Overview & Metrics")
	fmt.Println("----------------------------------------")

	// Get comprehensive metrics
	metrics := k.GetDebugMetrics()

	fmt.Printf("🚀 System Status:\n")
	fmt.Printf("   • Uptime: %s\n", time.Since(metrics.StartTime).Round(time.Second))
	fmt.Printf("   • Debug System: %v\n", k.IsDebugSystemEnabled())
	fmt.Printf("   • Web UI Running: %v\n", k.IsDebugUIRunning())
	fmt.Printf("   • Memory Usage: %s\n", formatBytes(metrics.MemoryUsage))
	fmt.Printf("   • Goroutines: %d\n", metrics.GoRoutines)

	fmt.Printf("\n📈 Performance Metrics:\n")
	fmt.Printf("   • Total Requests: %d\n", metrics.TotalRequests)
	fmt.Printf("   • Successful Chats: %d\n", metrics.SuccessfulChats)
	fmt.Printf("   • Failed Chats: %d\n", metrics.FailedChats)
	fmt.Printf("   • Average Response Time: %s\n", formatDuration(metrics.AvgResponseTime))
	fmt.Printf("   • Active Sessions: %d\n", metrics.ActiveSessions)

	fmt.Printf("\n🛡️  Security Metrics:\n")
	fmt.Printf("   • Security Events: %d\n", metrics.SecurityEvents)
	fmt.Printf("   • Blocked Requests: %d\n", metrics.BlockedRequests)
	fmt.Printf("   • Threat Detections: %d\n", metrics.ThreatDetections)

	fmt.Printf("\n💰 Token Usage:\n")
	fmt.Printf("   • Tokens Used: %d\n", metrics.TokensUsed)
	fmt.Printf("   • Estimated Cost: $%.4f\n", metrics.TokenCost)

	fmt.Println()
}

// demonstrateChatTracing shows chat flow tracing
func demonstrateChatTracing(k *kattie.Kattie) {
	fmt.Println("💬 DEMO 2: Chat Flow Tracing")
	fmt.Println("----------------------------------------")

	sessionID := k.NewSession()
	userID := "demo_user_chat"

	// Simulate chat conversations with debug tracing
	conversations := []string{
		"Hello, how can you help me today?",
		"What's the weather like?",
		"Can you explain quantum computing?",
		"Tell me a joke",
		"What are your capabilities?",
	}

	fmt.Printf("🗣️  Simulating %d chat conversations...\n", len(conversations))

	for i, message := range conversations {
		fmt.Printf("   %d. User: %s\n", i+1, message)

		// Create debug trace for this conversation
		trace := k.CreateDebugTrace(sessionID, userID)
		trace.AddEvent("chat", "start", "Chat conversation started", map[string]interface{}{
			"message_number": i + 1,
			"user_message":   message,
		})

		// Simulate chat processing time
		time.Sleep(time.Duration(rand.Intn(500)+200) * time.Millisecond)

		// Log simulated LLM response
		responses := []string{
			"Hello! I'm here to help you with various tasks and questions.",
			"I don't have access to real-time weather data, but I can help you find weather services.",
			"Quantum computing uses quantum mechanical phenomena to process information.",
			"Why don't scientists trust atoms? Because they make up everything!",
			"I can help with questions, explanations, coding, writing, and much more.",
		}

		response := responses[i]
		fmt.Printf("       Bot: %s\n", response)

		// Complete the trace
		trace.AddEvent("chat", "response", "Chat response generated", map[string]interface{}{
			"response_length": len(response),
			"simulated":       true,
		})
		trace.Complete()

		// Log chat completion
		k.LogDebugEvent("chat", "completed", "Chat conversation completed", map[string]interface{}{
			"session_id":      sessionID,
			"user_id":         userID,
			"message_number":  i + 1,
			"response_length": len(response),
			"duration_ms":     rand.Intn(500) + 200,
		})

		time.Sleep(time.Second)
	}

	fmt.Printf("✅ Chat tracing demo completed\n")
	fmt.Printf("🔍 Check the Chat Trace tab in the debug UI for real-time flow\n")
	fmt.Println()
}

// demonstrateIntentMonitoring shows intent execution monitoring
func demonstrateIntentMonitoring(k *kattie.Kattie) {
	fmt.Println("🔧 DEMO 3: Intent Execution Monitoring")
	fmt.Println("----------------------------------------")

	sessionID := k.NewSession()
	userID := "demo_user_intent"

	// Simulate various intent executions
	intents := []struct {
		Code       string
		Parameters map[string]interface{}
		Success    bool
		Duration   time.Duration
	}{
		{"calculate", map[string]interface{}{"expression": "2 + 2"}, true, 150 * time.Millisecond},
		{"get_weather", map[string]interface{}{"location": "New York"}, true, 300 * time.Millisecond},
		{"send_email", map[string]interface{}{"to": "demo@example.com", "subject": "Test"}, false, 200 * time.Millisecond},
		{"search_web", map[string]interface{}{"query": "artificial intelligence"}, true, 450 * time.Millisecond},
		{"translate", map[string]interface{}{"text": "Hello", "to": "spanish"}, true, 180 * time.Millisecond},
	}

	fmt.Printf("⚙️  Simulating %d intent executions...\n", len(intents))

	for i, intent := range intents {
		fmt.Printf("   %d. Intent: %s\n", i+1, intent.Code)

		// Create debug trace
		trace := k.CreateDebugTrace(sessionID, userID)

		// Simulate intent execution
		time.Sleep(intent.Duration)

		var err error
		if !intent.Success {
			err = fmt.Errorf("simulated intent failure")
		}

		// Add intent call to trace
		response := map[string]interface{}{
			"success": intent.Success,
			"result":  "simulated result",
		}
		trace.AddIntentCall(intent.Code, intent.Parameters, response, intent.Duration, intent.Success, err)

		// Log intent execution
		k.LogDebugEvent("intent", "execution", "Intent executed: "+intent.Code, map[string]interface{}{
			"intent_code": intent.Code,
			"parameters":  intent.Parameters,
			"success":     intent.Success,
			"duration_ms": intent.Duration.Milliseconds(),
			"session_id":  sessionID,
		})

		status := "✅ Success"
		if !intent.Success {
			status = "❌ Failed"
		}
		fmt.Printf("       Status: %s, Duration: %s\n", status, intent.Duration)

		trace.Complete()
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Printf("✅ Intent monitoring demo completed\n")
	fmt.Printf("🔍 Check the Intents tab in the debug UI for execution statistics\n")
	fmt.Println()
}

// demonstrateMiddlewareTracing shows middleware chain tracing
func demonstrateMiddlewareTracing(k *kattie.Kattie) {
	fmt.Println("⚙️  DEMO 4: Middleware Chain Tracing")
	fmt.Println("----------------------------------------")

	sessionID := k.NewSession()
	userID := "demo_user_middleware"

	// Simulate middleware chain execution
	middlewares := []struct {
		Name     string
		Priority int
		Duration time.Duration
		Success  bool
		Warnings []string
	}{
		{"timing", 10, 5 * time.Millisecond, true, nil},
		{"logging", 50, 12 * time.Millisecond, true, nil},
		{"security", 75, 45 * time.Millisecond, true, []string{"IP not in whitelist"}},
		{"validation", 100, 8 * time.Millisecond, true, nil},
		{"rate_limiting", 150, 25 * time.Millisecond, true, []string{"Approaching rate limit"}},
		{"permission", 250, 15 * time.Millisecond, false, []string{"Insufficient permissions"}},
		{"error_handling", 1000, 3 * time.Millisecond, true, nil},
	}

	fmt.Printf("🔗 Simulating middleware chain execution (%d middlewares)...\n", len(middlewares))

	trace := k.CreateDebugTrace(sessionID, userID)

	for i, mw := range middlewares {
		fmt.Printf("   %d. %s (Priority: %d)\n", i+1, mw.Name, mw.Priority)

		// Simulate middleware execution
		time.Sleep(mw.Duration)

		var err error
		if !mw.Success {
			err = fmt.Errorf("middleware %s failed", mw.Name)
		}

		// Add middleware step to trace
		trace.AddMiddlewareStep(mw.Name, mw.Priority, mw.Duration, mw.Success, mw.Warnings, err)

		// Log middleware execution
		k.LogDebugEvent("middleware", "execution", "Middleware executed: "+mw.Name, map[string]interface{}{
			"middleware_name": mw.Name,
			"priority":        mw.Priority,
			"success":         mw.Success,
			"duration_ms":     mw.Duration.Milliseconds(),
			"warnings":        mw.Warnings,
			"session_id":      sessionID,
		})

		status := "✅ Success"
		if !mw.Success {
			status = "❌ Failed"
		}
		if len(mw.Warnings) > 0 {
			status += fmt.Sprintf(" (⚠️  %d warnings)", len(mw.Warnings))
		}
		fmt.Printf("       Status: %s, Duration: %s\n", status, mw.Duration)
	}

	trace.Complete()

	fmt.Printf("✅ Middleware tracing demo completed\n")
	fmt.Printf("🔍 Check the Middleware tab in the debug UI for chain execution details\n")
	fmt.Println()
}

// demonstrateSecurityMonitoring shows security event monitoring
func demonstrateSecurityMonitoring(k *kattie.Kattie) {
	fmt.Println("🛡️  DEMO 5: Security Event Monitoring")
	fmt.Println("----------------------------------------")

	sessionID := k.NewSession()
	_ = "demo_user_security" // userID for demo purposes

	// Simulate security events
	securityEvents := []struct {
		Type        string
		ClientIP    string
		Blocked     bool
		SpamScore   float64
		ThreatScore float64
		Description string
	}{
		{"spam_detection", "192.168.1.100", false, 0.3, 0.1, "Low spam score detected"},
		{"threat_analysis", "203.0.113.50", false, 0.1, 0.4, "Suspicious pattern detected"},
		{"ip_reputation", "198.51.100.25", true, 0.8, 0.9, "Known malicious IP blocked"},
		{"rate_limiting", "10.0.0.45", false, 0.0, 0.0, "Rate limit warning issued"},
		{"honeypot", "172.16.0.75", true, 0.0, 1.0, "Honeypot trap triggered"},
	}

	fmt.Printf("🚨 Simulating %d security events...\n", len(securityEvents))

	for i, event := range securityEvents {
		fmt.Printf("   %d. %s from %s\n", i+1, event.Type, event.ClientIP)

		// Log security event
		k.LogDebugEvent("security", event.Type, "Security event: "+event.Description, map[string]interface{}{
			"client_ip":    event.ClientIP,
			"blocked":      event.Blocked,
			"spam_score":   event.SpamScore,
			"threat_score": event.ThreatScore,
			"event_type":   event.Type,
			"session_id":   sessionID,
		})

		status := "✅ Allowed"
		if event.Blocked {
			status = "🚫 Blocked"
		}
		fmt.Printf("       Status: %s, Spam: %.2f, Threat: %.2f\n",
			status, event.SpamScore, event.ThreatScore)
		fmt.Printf("       Description: %s\n", event.Description)

		time.Sleep(800 * time.Millisecond)
	}

	fmt.Printf("✅ Security monitoring demo completed\n")
	fmt.Printf("🔍 Check the Security tab in the debug UI for event details\n")
	fmt.Println()
}

// demonstrateProviderTracking shows provider performance tracking
func demonstrateProviderTracking(k *kattie.Kattie) {
	fmt.Println("🖥️  DEMO 6: Provider Performance Tracking")
	fmt.Println("----------------------------------------")

	// Simulate provider calls
	providers := []struct {
		Name       string
		Model      string
		Duration   time.Duration
		TokensUsed int
		Cost       float64
		Success    bool
	}{
		{"openai", "gpt-4", 850 * time.Millisecond, 150, 0.0045, true},
		{"deepseek", "deepseek-chat", 650 * time.Millisecond, 180, 0.0012, true},
		{"openrouter", "anthropic/claude-3", 1200 * time.Millisecond, 200, 0.0060, true},
		{"openai", "gpt-3.5-turbo", 450 * time.Millisecond, 120, 0.0018, true},
		{"deepseek", "deepseek-coder", 520 * time.Millisecond, 220, 0.0015, false},
	}

	fmt.Printf("🌐 Simulating %d provider API calls...\n", len(providers))

	for i, provider := range providers {
		fmt.Printf("   %d. %s/%s\n", i+1, provider.Name, provider.Model)

		// Simulate provider call
		time.Sleep(provider.Duration)

		if !provider.Success {
			_ = fmt.Errorf("provider API error: timeout") // Simulated error
		}

		// Log provider call
		k.LogDebugEvent("provider", "api_call", "Provider API call: "+provider.Name, map[string]interface{}{
			"provider":    provider.Name,
			"model":       provider.Model,
			"tokens_used": provider.TokensUsed,
			"cost":        provider.Cost,
			"success":     provider.Success,
			"duration_ms": provider.Duration.Milliseconds(),
		})

		status := "✅ Success"
		if !provider.Success {
			status = "❌ Failed"
		}
		fmt.Printf("       Status: %s, Duration: %s, Tokens: %d, Cost: $%.4f\n",
			status, provider.Duration, provider.TokensUsed, provider.Cost)

		time.Sleep(300 * time.Millisecond)
	}

	fmt.Printf("✅ Provider tracking demo completed\n")
	fmt.Printf("🔍 Check the Providers tab in the debug UI for performance metrics\n")
	fmt.Println()
}

// demonstrateRealTimeEvents shows real-time event streaming
func demonstrateRealTimeEvents(k *kattie.Kattie) {
	fmt.Println("📡 DEMO 7: Real-time Event Stream")
	fmt.Println("----------------------------------------")

	fmt.Printf("🔄 Generating real-time events for WebSocket streaming...\n")

	eventTypes := []string{"system", "user", "api", "cache", "database", "notification"}

	for i := 1; i <= 10; i++ {
		eventType := eventTypes[rand.Intn(len(eventTypes))]

		k.LogDebugEvent(eventType, "activity", fmt.Sprintf("Real-time event #%d", i), map[string]interface{}{
			"event_id":    fmt.Sprintf("rt_%d", i),
			"timestamp":   time.Now().Unix(),
			"real_time":   true,
			"stream_demo": true,
		})

		fmt.Printf("   📨 Event #%d: %s activity\n", i, eventType)
		time.Sleep(time.Duration(rand.Intn(800)+200) * time.Millisecond)
	}

	fmt.Printf("✅ Real-time event streaming demo completed\n")
	fmt.Printf("🔍 Events are streamed live to connected WebSocket clients\n")
	fmt.Println()
}

// demonstrateDebugTraceIntegration shows comprehensive debug trace integration
func demonstrateDebugTraceIntegration(k *kattie.Kattie) {
	fmt.Println("🔍 DEMO 8: Debug Trace Integration")
	fmt.Println("----------------------------------------")

	sessionID := k.NewSession()
	userID := "demo_user_trace"

	fmt.Printf("🕵️  Creating comprehensive debug trace...\n")

	// Create a comprehensive debug trace
	trace := k.CreateDebugTrace(sessionID, userID)

	// Simulate complete request flow
	trace.AddEvent("request", "start", "Request processing started", map[string]interface{}{
		"endpoint": "/api/chat",
		"method":   "POST",
	})

	// Add security check
	trace.AddSecurityCheck("192.168.1.100", 0.2, 0.1, 0.8, false,
		[]string{"clean_ip"}, []string{"ip_check_passed"}, 45*time.Millisecond)

	// Add middleware steps
	trace.AddMiddlewareStep("auth", 50, 15*time.Millisecond, true, nil, nil)
	trace.AddMiddlewareStep("validation", 100, 8*time.Millisecond, true,
		[]string{"minor validation warning"}, nil)

	// Add intent calls
	trace.AddIntentCall("process_message", map[string]interface{}{
		"message": "Hello world",
		"context": "demo",
	}, map[string]interface{}{
		"response": "Message processed successfully",
		"tokens":   25,
	}, 200*time.Millisecond, true, nil)

	// Complete trace
	trace.Complete()

	// Get trace data
	traceData := trace.GetTraceData()

	fmt.Printf("📊 Trace Summary:\n")
	fmt.Printf("   • Session ID: %s\n", traceData.SessionID)
	fmt.Printf("   • User ID: %s\n", traceData.UserID)
	fmt.Printf("   • Total Duration: %s\n", traceData.Duration)
	fmt.Printf("   • Intent Calls: %d\n", len(traceData.IntentsCalled))
	fmt.Printf("   • Middleware Steps: %d\n", len(traceData.Middleware))
	fmt.Printf("   • Security Checks: %v\n", traceData.Security != nil)

	fmt.Printf("✅ Debug trace integration demo completed\n")
	fmt.Printf("🔍 Complete trace data is available in the debug UI\n")
	fmt.Println()
}

// generateContinuousActivity generates continuous activity for monitoring
func generateContinuousActivity(k *kattie.Kattie) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	eventCount := 0
	activities := []struct {
		Type     string
		Category string
		Message  string
	}{
		{"chat", "message", "User conversation"},
		{"intent", "execution", "Intent processing"},
		{"middleware", "chain", "Middleware execution"},
		{"security", "scan", "Security validation"},
		{"provider", "api", "LLM API call"},
		{"usage", "tracking", "Usage statistics"},
		{"system", "health", "Health check"},
		{"cache", "operation", "Cache access"},
		{"database", "query", "Database operation"},
		{"notification", "send", "User notification"},
	}

	for range ticker.C {
		eventCount++
		activity := activities[rand.Intn(len(activities))]

		k.LogDebugEvent(activity.Type, activity.Category,
			fmt.Sprintf("%s #%d", activity.Message, eventCount),
			map[string]interface{}{
				"continuous":  true,
				"count":       eventCount,
				"timestamp":   time.Now().Unix(),
				"demo_mode":   true,
				"random_data": rand.Intn(1000),
			})

		fmt.Printf("🔄 Activity #%d: %s - %s\n", eventCount, activity.Type, activity.Message)

		// Add some variety with different event intensities
		if eventCount%5 == 0 {
			// Generate burst of events
			for i := 0; i < 3; i++ {
				burstActivity := activities[rand.Intn(len(activities))]
				k.LogDebugEvent(burstActivity.Type, "burst", "Burst event", map[string]interface{}{
					"burst": true,
					"count": eventCount,
				})
			}
			fmt.Printf("   💥 Generated burst of 3 events\n")
		}

		// Stop after reasonable amount for demo
		if eventCount >= 50 {
			fmt.Printf("🛑 Continuous activity demo completed\n")
			fmt.Printf("🌐 Debug UI remains active at: %s\n", k.GetDebugURL())
			break
		}
	}
}

// Helper functions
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

func formatDuration(d time.Duration) string {
	if d < time.Microsecond {
		return fmt.Sprintf("%dns", d.Nanoseconds())
	} else if d < time.Millisecond {
		return fmt.Sprintf("%.1fμs", float64(d.Nanoseconds())/1000)
	} else if d < time.Second {
		return fmt.Sprintf("%.1fms", float64(d.Nanoseconds())/1000000)
	} else {
		return d.Round(time.Millisecond).String()
	}
}
