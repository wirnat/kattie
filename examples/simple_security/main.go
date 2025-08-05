package main

import (
	"fmt"
	"log"
	"time"

	"github.com/wirnat/kattie"
)

func main() {
	fmt.Println("🔒 Kattie Simple Security Demo")
	fmt.Println("===============================")

	// Simple security configuration
	config := kattie.Config{
		Redis: kattie.RedisConfig{
			Address: "localhost:6379",
			DB:      0,
		},
		Security: kattie.SecurityConfig{
			Enabled:               true,
			RedisPrefix:           "kattie:security:simple:",
			EnableIPBlocking:      true,
			EnableSpamDetection:   true,
			EnableThreatAnalysis:  true,
			EnableHoneypot:        false, // Disabled for simplicity
			EnableSecurityLogging: true,

			// Moderate security settings
			IPBlockDuration:     time.Hour,
			MaxFailedAttempts:   5,
			SuspiciousThreshold: 3,

			SpamScoreThreshold:         0.7,
			ContentSimilarityThreshold: 0.8,
			DuplicateWindowSize:        time.Minute,

			ThreatScoreThreshold:  0.6,
			AnalysisWindowSize:    5 * time.Minute,
			PatternMatchThreshold: 2,

			WhitelistedIPs: []string{"127.0.0.1", "::1"},
		},
	}

	// Initialize Kattie
	k, err := kattie.New(config)
	if err != nil {
		log.Fatalf("Failed to initialize Kattie: %v", err)
	}

	fmt.Printf("✅ Kattie initialized with Security System\n")
	fmt.Printf("🔒 Security Status: %v\n\n", k.IsSecuritySystemEnabled())

	// Test 1: Check security stats
	fmt.Println("📊 Security Statistics:")
	stats := k.GetSecurityStats()
	fmt.Printf("   • Blocked IPs: %d\n", stats.BlockedIPsCount)
	fmt.Printf("   • Suspicious IPs: %d\n", stats.SuspiciousIPsCount)
	fmt.Printf("   • Threat Patterns: %d\n", stats.ThreatPatternsCount)

	// Test 2: IP reputation check
	fmt.Println("\n🌐 IP Reputation Test:")
	testIPs := []string{"127.0.0.1", "8.8.8.8", "192.168.1.100"}
	for _, ip := range testIPs {
		reputation := k.GetIPReputation(ip)
		blocked := k.IsIPBlocked(ip)
		fmt.Printf("   • %s: Reputation=%.2f, Blocked=%v\n", ip, reputation, blocked)
	}

	// Test 3: Content analysis
	fmt.Println("\n🛡️  Content Analysis Test:")
	testContents := []struct {
		name    string
		content string
	}{
		{"Normal", "Hello, how can I help you today?"},
		{"Spam", "BUY NOW!!! CLICK HERE FOR FREE MONEY!!!"},
		{"Threat", "'; DROP TABLE users; SELECT * FROM admin --"},
	}

	for _, test := range testContents {
		score, err := k.AnalyzeContent(test.content, "test_user")
		if err != nil {
			fmt.Printf("   • %s: Error - %v\n", test.name, err)
		} else {
			status := "✅ Clean"
			if score >= 0.7 {
				status = "🚫 High Risk"
			} else if score >= 0.4 {
				status = "⚠️  Suspicious"
			}
			fmt.Printf("   • %s: Score=%.2f, Status=%s\n", test.name, score, status)
		}
	}

	// Test 4: Manual IP blocking
	fmt.Println("\n🚫 IP Management Test:")
	testIP := "203.0.113.1"

	fmt.Printf("   Before: Is %s blocked? %v\n", testIP, k.IsIPBlocked(testIP))

	err = k.BlockIP(testIP, "Test blocking")
	if err != nil {
		fmt.Printf("   Error blocking IP: %v\n", err)
	} else {
		fmt.Printf("   ✅ Successfully blocked %s\n", testIP)
		fmt.Printf("   After: Is %s blocked? %v\n", testIP, k.IsIPBlocked(testIP))
	}

	// Test 5: Configuration display
	fmt.Println("\n⚙️  Security Configuration:")
	secConfig := k.GetSecurityConfig()
	fmt.Printf("   • IP Blocking: %v\n", secConfig.EnableIPBlocking)
	fmt.Printf("   • Spam Detection: %v\n", secConfig.EnableSpamDetection)
	fmt.Printf("   • Threat Analysis: %v\n", secConfig.EnableThreatAnalysis)
	fmt.Printf("   • Spam Threshold: %.2f\n", secConfig.SpamScoreThreshold)
	fmt.Printf("   • Threat Threshold: %.2f\n", secConfig.ThreatScoreThreshold)
	fmt.Printf("   • Whitelisted IPs: %v\n", secConfig.WhitelistedIPs)

	fmt.Println("\n🎯 Simple Security Demo completed!")
	fmt.Println("The Security System is now active and monitoring.")
}
