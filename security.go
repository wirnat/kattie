package kattie

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

// SecurityManager manages advanced security features including threat detection,
// spam prevention, IP blocking, and fraud detection
type SecurityManager struct {
	config         SecurityConfig
	redisClient    *redis.Client
	logger         *zap.Logger
	ipReputation   *IPReputationSystem
	spamDetector   *SpamDetector
	threatAnalyzer *ThreatAnalyzer
	honeypotTraps  *HoneypotSystem
	mu             sync.RWMutex

	// In-memory caches for performance
	blockedIPs     map[string]*IPBlock
	suspiciousIPs  map[string]*SuspiciousActivity
	threatPatterns []*ThreatPattern
}

// SecurityConfig holds security system configuration
type SecurityConfig struct {
	Enabled               bool   `json:"enabled" yaml:"enabled"`
	RedisPrefix           string `json:"redis_prefix" yaml:"redis_prefix"`
	EnableIPBlocking      bool   `json:"enable_ip_blocking" yaml:"enable_ip_blocking"`
	EnableSpamDetection   bool   `json:"enable_spam_detection" yaml:"enable_spam_detection"`
	EnableThreatAnalysis  bool   `json:"enable_threat_analysis" yaml:"enable_threat_analysis"`
	EnableHoneypot        bool   `json:"enable_honeypot" yaml:"enable_honeypot"`
	EnableSecurityLogging bool   `json:"enable_security_logging" yaml:"enable_security_logging"`

	// IP Blocking configuration
	IPBlockDuration     time.Duration `json:"ip_block_duration" yaml:"ip_block_duration"`
	MaxFailedAttempts   int           `json:"max_failed_attempts" yaml:"max_failed_attempts"`
	SuspiciousThreshold int           `json:"suspicious_threshold" yaml:"suspicious_threshold"`

	// Spam detection configuration
	SpamScoreThreshold         float64       `json:"spam_score_threshold" yaml:"spam_score_threshold"`
	ContentSimilarityThreshold float64       `json:"content_similarity_threshold" yaml:"content_similarity_threshold"`
	DuplicateWindowSize        time.Duration `json:"duplicate_window_size" yaml:"duplicate_window_size"`

	// Threat analysis configuration
	ThreatScoreThreshold  float64       `json:"threat_score_threshold" yaml:"threat_score_threshold"`
	AnalysisWindowSize    time.Duration `json:"analysis_window_size" yaml:"analysis_window_size"`
	PatternMatchThreshold int           `json:"pattern_match_threshold" yaml:"pattern_match_threshold"`

	// Rate limiting (advanced)
	AdvancedRateLimiting bool `json:"advanced_rate_limiting" yaml:"advanced_rate_limiting"`
	BurstProtection      bool `json:"burst_protection" yaml:"burst_protection"`
	AdaptiveThrottling   bool `json:"adaptive_throttling" yaml:"adaptive_throttling"`

	// Whitelisting
	WhitelistedIPs   []string `json:"whitelisted_ips" yaml:"whitelisted_ips"`
	WhitelistedUsers []string `json:"whitelisted_users" yaml:"whitelisted_users"`

	// Security alerts
	EnableAlerts   bool          `json:"enable_alerts" yaml:"enable_alerts"`
	AlertThreshold int           `json:"alert_threshold" yaml:"alert_threshold"`
	AlertCooldown  time.Duration `json:"alert_cooldown" yaml:"alert_cooldown"`
}

// DefaultSecurityConfig returns default security configuration
func DefaultSecurityConfig() SecurityConfig {
	return SecurityConfig{
		Enabled:                    true,
		RedisPrefix:                "kattie:security:",
		EnableIPBlocking:           true,
		EnableSpamDetection:        true,
		EnableThreatAnalysis:       true,
		EnableHoneypot:             true,
		EnableSecurityLogging:      true,
		IPBlockDuration:            24 * time.Hour,
		MaxFailedAttempts:          10,
		SuspiciousThreshold:        5,
		SpamScoreThreshold:         0.7,
		ContentSimilarityThreshold: 0.8,
		DuplicateWindowSize:        time.Minute,
		ThreatScoreThreshold:       0.6,
		AnalysisWindowSize:         5 * time.Minute,
		PatternMatchThreshold:      3,
		AdvancedRateLimiting:       true,
		BurstProtection:            true,
		AdaptiveThrottling:         true,
		EnableAlerts:               true,
		AlertThreshold:             5,
		AlertCooldown:              time.Hour,
		WhitelistedIPs:             []string{"127.0.0.1", "::1"},
		WhitelistedUsers:           []string{},
	}
}

// NewSecurityManager creates a new security manager
func NewSecurityManager(config SecurityConfig, redisClient *redis.Client, logger *zap.Logger) *SecurityManager {
	if config.RedisPrefix == "" {
		config.RedisPrefix = "kattie:security:"
	}

	sm := &SecurityManager{
		config:         config,
		redisClient:    redisClient,
		logger:         logger,
		blockedIPs:     make(map[string]*IPBlock),
		suspiciousIPs:  make(map[string]*SuspiciousActivity),
		threatPatterns: make([]*ThreatPattern, 0),
	}

	// Initialize subsystems
	if config.EnableIPBlocking {
		sm.ipReputation = NewIPReputationSystem(config, redisClient, logger)
	}

	if config.EnableSpamDetection {
		sm.spamDetector = NewSpamDetector(config, redisClient, logger)
	}

	if config.EnableThreatAnalysis {
		sm.threatAnalyzer = NewThreatAnalyzer(config, redisClient, logger)
	}

	if config.EnableHoneypot {
		sm.honeypotTraps = NewHoneypotSystem(config, redisClient, logger)
	}

	// Load default threat patterns
	sm.loadDefaultThreatPatterns()

	return sm
}

// SecurityContext holds security-related request context
type SecurityContext struct {
	ClientIP        string                 `json:"client_ip"`
	UserAgent       string                 `json:"user_agent"`
	UserID          string                 `json:"user_id"`
	SessionID       string                 `json:"session_id"`
	RequestContent  string                 `json:"request_content"`
	RequestMetadata map[string]interface{} `json:"request_metadata"`
	Timestamp       time.Time              `json:"timestamp"`

	// Security scores
	SpamScore       float64 `json:"spam_score"`
	ThreatScore     float64 `json:"threat_score"`
	ReputationScore float64 `json:"reputation_score"`

	// Security flags
	IsBlocked       bool `json:"is_blocked"`
	IsSuspicious    bool `json:"is_suspicious"`
	IsWhitelisted   bool `json:"is_whitelisted"`
	TriggerHoneypot bool `json:"trigger_honeypot"`

	// Analysis results
	DetectedPatterns   []string            `json:"detected_patterns"`
	SecurityViolations []SecurityViolation `json:"security_violations"`
	BlockReason        string              `json:"block_reason,omitempty"`
}

// SecurityViolation represents a security rule violation
type SecurityViolation struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	Score       float64   `json:"score"`
	Timestamp   time.Time `json:"timestamp"`
	Evidence    string    `json:"evidence,omitempty"`
}

// IPBlock represents a blocked IP address
type IPBlock struct {
	IP             string              `json:"ip"`
	Reason         string              `json:"reason"`
	BlockedAt      time.Time           `json:"blocked_at"`
	ExpiresAt      time.Time           `json:"expires_at"`
	FailedAttempts int                 `json:"failed_attempts"`
	LastViolation  time.Time           `json:"last_violation"`
	Violations     []SecurityViolation `json:"violations"`
}

// SuspiciousActivity tracks suspicious behavior patterns
type SuspiciousActivity struct {
	IP             string              `json:"ip"`
	UserID         string              `json:"user_id"`
	FirstSeen      time.Time           `json:"first_seen"`
	LastSeen       time.Time           `json:"last_seen"`
	RequestCount   int                 `json:"request_count"`
	ViolationCount int                 `json:"violation_count"`
	SuspicionScore float64             `json:"suspicion_score"`
	Patterns       []string            `json:"patterns"`
	Violations     []SecurityViolation `json:"violations"`
}

// ThreatPattern defines patterns for threat detection
type ThreatPattern struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Pattern     *regexp.Regexp         `json:"-"`
	PatternStr  string                 `json:"pattern"`
	Severity    string                 `json:"severity"`
	Score       float64                `json:"score"`
	Description string                 `json:"description"`
	Category    string                 `json:"category"`
	Enabled     bool                   `json:"enabled"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// SecurityEvent represents a security-related event
type SecurityEvent struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Severity   string                 `json:"severity"`
	Message    string                 `json:"message"`
	ClientIP   string                 `json:"client_ip"`
	UserID     string                 `json:"user_id"`
	SessionID  string                 `json:"session_id"`
	IntentCode string                 `json:"intent_code,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
	Details    map[string]interface{} `json:"details,omitempty"`
	Action     string                 `json:"action,omitempty"`
}

// ValidateRequest performs comprehensive security validation on a request
func (sm *SecurityManager) ValidateRequest(ctx context.Context, secCtx *SecurityContext) error {
	if !sm.config.Enabled {
		return nil
	}

	sm.mu.RLock()
	defer sm.mu.RUnlock()

	// Check if IP is whitelisted
	if sm.isWhitelisted(secCtx.ClientIP, secCtx.UserID) {
		secCtx.IsWhitelisted = true
		return nil
	}

	// Check if IP is blocked
	if sm.config.EnableIPBlocking && sm.isIPBlocked(secCtx.ClientIP) {
		secCtx.IsBlocked = true
		secCtx.BlockReason = "IP address is blocked due to security violations"
		sm.logSecurityEvent("IP_BLOCKED", "HIGH", secCtx.ClientIP, secCtx.UserID, secCtx.SessionID,
			fmt.Sprintf("Blocked IP %s attempted access", secCtx.ClientIP))
		return fmt.Errorf("access denied: IP address blocked")
	}

	// Spam detection
	if sm.config.EnableSpamDetection && sm.spamDetector != nil {
		spamScore, err := sm.spamDetector.AnalyzeContent(ctx, secCtx.RequestContent, secCtx.UserID)
		if err != nil {
			sm.logger.Warn("spam detection failed", zap.Error(err))
		} else {
			secCtx.SpamScore = spamScore
			if spamScore >= sm.config.SpamScoreThreshold {
				secCtx.SecurityViolations = append(secCtx.SecurityViolations, SecurityViolation{
					Type:        "SPAM_DETECTED",
					Severity:    "MEDIUM",
					Description: fmt.Sprintf("Content spam score: %.2f", spamScore),
					Score:       spamScore,
					Timestamp:   time.Now(),
				})
				sm.recordSuspiciousActivity(secCtx.ClientIP, secCtx.UserID, "SPAM_DETECTED")
			}
		}
	}

	// Threat analysis
	if sm.config.EnableThreatAnalysis && sm.threatAnalyzer != nil {
		threatScore, patterns, err := sm.threatAnalyzer.AnalyzeRequest(ctx, secCtx)
		if err != nil {
			sm.logger.Warn("threat analysis failed", zap.Error(err))
		} else {
			secCtx.ThreatScore = threatScore
			secCtx.DetectedPatterns = patterns
			if threatScore >= sm.config.ThreatScoreThreshold {
				secCtx.SecurityViolations = append(secCtx.SecurityViolations, SecurityViolation{
					Type:        "THREAT_DETECTED",
					Severity:    "HIGH",
					Description: fmt.Sprintf("Threat score: %.2f, Patterns: %v", threatScore, patterns),
					Score:       threatScore,
					Timestamp:   time.Now(),
					Evidence:    strings.Join(patterns, ", "),
				})
				sm.recordSuspiciousActivity(secCtx.ClientIP, secCtx.UserID, "THREAT_DETECTED")
			}
		}
	}

	// Honeypot detection
	if sm.config.EnableHoneypot && sm.honeypotTraps != nil {
		if sm.honeypotTraps.ShouldTrigger(secCtx) {
			secCtx.TriggerHoneypot = true
			sm.logSecurityEvent("HONEYPOT_TRIGGERED", "HIGH", secCtx.ClientIP, secCtx.UserID, secCtx.SessionID,
				"Honeypot trap triggered")
			// Don't block immediately, let honeypot collect information
		}
	}

	// Check if we should block based on accumulated violations
	if sm.shouldBlock(secCtx) {
		sm.blockIP(secCtx.ClientIP, "Multiple security violations", secCtx.SecurityViolations)
		secCtx.IsBlocked = true
		secCtx.BlockReason = "IP blocked due to multiple security violations"
		return fmt.Errorf("access denied: security violations detected")
	}

	// Update reputation score
	if sm.ipReputation != nil {
		reputationScore := sm.ipReputation.GetReputationScore(secCtx.ClientIP)
		secCtx.ReputationScore = reputationScore
	}

	// Mark as suspicious if needed
	if sm.isSuspicious(secCtx) {
		secCtx.IsSuspicious = true
		sm.recordSuspiciousActivity(secCtx.ClientIP, secCtx.UserID, "SUSPICIOUS_ACTIVITY")
	}

	return nil
}

// isWhitelisted checks if IP or user is whitelisted
func (sm *SecurityManager) isWhitelisted(clientIP, userID string) bool {
	// Check IP whitelist
	for _, whiteIP := range sm.config.WhitelistedIPs {
		if clientIP == whiteIP {
			return true
		}
		// Check CIDR notation
		if strings.Contains(whiteIP, "/") {
			_, network, err := net.ParseCIDR(whiteIP)
			if err == nil {
				ip := net.ParseIP(clientIP)
				if ip != nil && network.Contains(ip) {
					return true
				}
			}
		}
	}

	// Check user whitelist
	for _, whiteUser := range sm.config.WhitelistedUsers {
		if userID == whiteUser {
			return true
		}
	}

	return false
}

// isIPBlocked checks if IP is currently blocked
func (sm *SecurityManager) isIPBlocked(clientIP string) bool {
	if block, exists := sm.blockedIPs[clientIP]; exists {
		if time.Now().Before(block.ExpiresAt) {
			return true
		}
		// Block expired, remove it
		delete(sm.blockedIPs, clientIP)
		sm.removeIPBlockFromRedis(clientIP)
	}

	// Check Redis for persistence
	return sm.isIPBlockedInRedis(clientIP)
}

// shouldBlock determines if IP should be blocked based on security context
func (sm *SecurityManager) shouldBlock(secCtx *SecurityContext) bool {
	// Count high-severity violations
	highSeverityCount := 0
	for _, violation := range secCtx.SecurityViolations {
		if violation.Severity == "HIGH" {
			highSeverityCount++
		}
	}

	// Block if multiple high-severity violations
	if highSeverityCount >= 2 {
		return true
	}

	// Block if threat score is very high
	if secCtx.ThreatScore >= 0.9 {
		return true
	}

	// Block if spam score is very high
	if secCtx.SpamScore >= 0.9 {
		return true
	}

	return false
}

// isSuspicious determines if activity is suspicious
func (sm *SecurityManager) isSuspicious(secCtx *SecurityContext) bool {
	// Any violations make it suspicious
	if len(secCtx.SecurityViolations) > 0 {
		return true
	}

	// High scores are suspicious
	if secCtx.ThreatScore >= 0.4 || secCtx.SpamScore >= 0.4 {
		return true
	}

	// Low reputation score is suspicious
	if secCtx.ReputationScore < 0.3 {
		return true
	}

	return false
}

// blockIP blocks an IP address
func (sm *SecurityManager) blockIP(clientIP, reason string, violations []SecurityViolation) {
	block := &IPBlock{
		IP:             clientIP,
		Reason:         reason,
		BlockedAt:      time.Now(),
		ExpiresAt:      time.Now().Add(sm.config.IPBlockDuration),
		FailedAttempts: len(violations),
		LastViolation:  time.Now(),
		Violations:     violations,
	}

	sm.blockedIPs[clientIP] = block
	sm.storeIPBlockInRedis(block)

	sm.logSecurityEvent("IP_BLOCKED", "HIGH", clientIP, "", "",
		fmt.Sprintf("IP blocked: %s", reason))
}

// recordSuspiciousActivity records suspicious activity for analysis
func (sm *SecurityManager) recordSuspiciousActivity(clientIP, userID, pattern string) {
	activity, exists := sm.suspiciousIPs[clientIP]
	if !exists {
		activity = &SuspiciousActivity{
			IP:         clientIP,
			UserID:     userID,
			FirstSeen:  time.Now(),
			Patterns:   make([]string, 0),
			Violations: make([]SecurityViolation, 0),
		}
		sm.suspiciousIPs[clientIP] = activity
	}

	activity.LastSeen = time.Now()
	activity.RequestCount++
	activity.ViolationCount++
	activity.SuspicionScore = sm.calculateSuspicionScore(activity)

	// Add pattern if not already present
	found := false
	for _, p := range activity.Patterns {
		if p == pattern {
			found = true
			break
		}
	}
	if !found {
		activity.Patterns = append(activity.Patterns, pattern)
	}

	// Store in Redis for persistence
	sm.storeSuspiciousActivityInRedis(activity)
}

// calculateSuspicionScore calculates suspicion score based on activity
func (sm *SecurityManager) calculateSuspicionScore(activity *SuspiciousActivity) float64 {
	score := 0.0

	// Base score from violation count
	score += float64(activity.ViolationCount) * 0.1

	// Score from pattern diversity
	score += float64(len(activity.Patterns)) * 0.05

	// Score from frequency
	duration := time.Since(activity.FirstSeen)
	if duration > 0 {
		frequency := float64(activity.RequestCount) / duration.Hours()
		score += frequency * 0.02
	}

	// Cap at 1.0
	if score > 1.0 {
		score = 1.0
	}

	return score
}

// loadDefaultThreatPatterns loads default threat detection patterns
func (sm *SecurityManager) loadDefaultThreatPatterns() {
	patterns := []*ThreatPattern{
		{
			ID:          "sql_injection",
			Name:        "SQL Injection",
			PatternStr:  `(?i)(union|select|insert|update|delete|drop|create|alter|exec|execute)\s+.*\s*(from|into|where|set|values)`,
			Severity:    "HIGH",
			Score:       0.9,
			Description: "Potential SQL injection attempt",
			Category:    "injection",
			Enabled:     true,
		},
		{
			ID:          "xss_attempt",
			Name:        "XSS Attempt",
			PatternStr:  `(?i)<script[^>]*>.*?</script>|javascript:|on\w+\s*=`,
			Severity:    "HIGH",
			Score:       0.8,
			Description: "Potential XSS attack",
			Category:    "xss",
			Enabled:     true,
		},
		{
			ID:          "command_injection",
			Name:        "Command Injection",
			PatternStr:  `(?i)(;|\||&|&&|\$\(|` + "`" + `)(cat|ls|pwd|whoami|uname|id|ps|netstat|wget|curl|nc|bash|sh|python|perl|ruby|php|java)`,
			Severity:    "HIGH",
			Score:       0.9,
			Description: "Potential command injection",
			Category:    "injection",
			Enabled:     true,
		},
		{
			ID:          "path_traversal",
			Name:        "Path Traversal",
			PatternStr:  `\.\./|\.\.\\|%2e%2e%2f|%2e%2e\\`,
			Severity:    "MEDIUM",
			Score:       0.7,
			Description: "Path traversal attempt",
			Category:    "traversal",
			Enabled:     true,
		},
		{
			ID:          "suspicious_keywords",
			Name:        "Suspicious Keywords",
			PatternStr:  `(?i)(hack|exploit|vulnerability|payload|shell|backdoor|malware|virus|trojan)`,
			Severity:    "MEDIUM",
			Score:       0.5,
			Description: "Suspicious security-related keywords",
			Category:    "suspicious",
			Enabled:     true,
		},
	}

	for _, pattern := range patterns {
		compiled, err := regexp.Compile(pattern.PatternStr)
		if err != nil {
			sm.logger.Error("failed to compile threat pattern",
				zap.String("pattern_id", pattern.ID),
				zap.Error(err))
			continue
		}
		pattern.Pattern = compiled
		sm.threatPatterns = append(sm.threatPatterns, pattern)
	}

	sm.logger.Info("loaded threat patterns", zap.Int("count", len(sm.threatPatterns)))
}

// logSecurityEvent logs security events for monitoring and alerting
func (sm *SecurityManager) logSecurityEvent(eventType, severity, clientIP, userID, sessionID, message string) {
	if !sm.config.EnableSecurityLogging {
		return
	}

	event := SecurityEvent{
		ID:        fmt.Sprintf("sec_%d", time.Now().UnixNano()),
		Type:      eventType,
		Severity:  severity,
		Message:   message,
		ClientIP:  clientIP,
		UserID:    userID,
		SessionID: sessionID,
		Timestamp: time.Now(),
	}

	// Log to structured logger
	fields := []zap.Field{
		zap.String("event_id", event.ID),
		zap.String("event_type", event.Type),
		zap.String("severity", event.Severity),
		zap.String("client_ip", event.ClientIP),
		zap.String("user_id", event.UserID),
		zap.String("session_id", event.SessionID),
		zap.String("message", event.Message),
	}

	switch severity {
	case "HIGH":
		sm.logger.Error("security event", fields...)
	case "MEDIUM":
		sm.logger.Warn("security event", fields...)
	default:
		sm.logger.Info("security event", fields...)
	}

	// Store in Redis for analysis
	if sm.redisClient != nil {
		eventJSON, _ := json.Marshal(event)
		key := sm.config.RedisPrefix + "events:" + event.ID
		sm.redisClient.Set(context.Background(), key, eventJSON, 24*time.Hour)

		// Add to events list for analytics
		listKey := sm.config.RedisPrefix + "events:list"
		sm.redisClient.LPush(context.Background(), listKey, event.ID)
		sm.redisClient.LTrim(context.Background(), listKey, 0, 999) // Keep last 1000 events
	}
}

// Redis persistence helpers
func (sm *SecurityManager) storeIPBlockInRedis(block *IPBlock) {
	if sm.redisClient == nil {
		return
	}

	key := sm.config.RedisPrefix + "blocked_ips:" + block.IP
	data, _ := json.Marshal(block)
	sm.redisClient.Set(context.Background(), key, data, sm.config.IPBlockDuration)
}

func (sm *SecurityManager) isIPBlockedInRedis(clientIP string) bool {
	if sm.redisClient == nil {
		return false
	}

	key := sm.config.RedisPrefix + "blocked_ips:" + clientIP
	exists := sm.redisClient.Exists(context.Background(), key).Val()
	return exists > 0
}

func (sm *SecurityManager) removeIPBlockFromRedis(clientIP string) {
	if sm.redisClient == nil {
		return
	}

	key := sm.config.RedisPrefix + "blocked_ips:" + clientIP
	sm.redisClient.Del(context.Background(), key)
}

func (sm *SecurityManager) storeSuspiciousActivityInRedis(activity *SuspiciousActivity) {
	if sm.redisClient == nil {
		return
	}

	key := sm.config.RedisPrefix + "suspicious:" + activity.IP
	data, _ := json.Marshal(activity)
	sm.redisClient.Set(context.Background(), key, data, 7*24*time.Hour) // Keep for 7 days
}

// Public API methods

// GetSecurityStats returns security statistics
func (sm *SecurityManager) GetSecurityStats() SecurityStats {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	return SecurityStats{
		BlockedIPsCount:     len(sm.blockedIPs),
		SuspiciousIPsCount:  len(sm.suspiciousIPs),
		ThreatPatternsCount: len(sm.threatPatterns),
		EventsLast24h:       sm.getEventCount(24 * time.Hour),
		HighSeverityEvents:  sm.getHighSeverityEventCount(24 * time.Hour),
		TopThreatPatterns:   sm.getTopThreatPatterns(),
		TopBlockedIPs:       sm.getTopBlockedIPs(),
	}
}

// SecurityStats holds security system statistics
type SecurityStats struct {
	BlockedIPsCount     int            `json:"blocked_ips_count"`
	SuspiciousIPsCount  int            `json:"suspicious_ips_count"`
	ThreatPatternsCount int            `json:"threat_patterns_count"`
	EventsLast24h       int            `json:"events_last_24h"`
	HighSeverityEvents  int            `json:"high_severity_events"`
	TopThreatPatterns   []PatternStats `json:"top_threat_patterns"`
	TopBlockedIPs       []IPStats      `json:"top_blocked_ips"`
}

// PatternStats holds statistics for threat patterns
type PatternStats struct {
	Pattern string `json:"pattern"`
	Count   int    `json:"count"`
}

// IPStats holds statistics for IP addresses
type IPStats struct {
	IP    string `json:"ip"`
	Count int    `json:"count"`
}

// Helper methods for stats
func (sm *SecurityManager) getEventCount(duration time.Duration) int {
	// Implementation would query Redis for events in the time window
	return 0 // Placeholder
}

func (sm *SecurityManager) getHighSeverityEventCount(duration time.Duration) int {
	// Implementation would query Redis for high severity events
	return 0 // Placeholder
}

func (sm *SecurityManager) getTopThreatPatterns() []PatternStats {
	// Implementation would analyze pattern matches
	return []PatternStats{} // Placeholder
}

func (sm *SecurityManager) getTopBlockedIPs() []IPStats {
	stats := make([]IPStats, 0, len(sm.blockedIPs))
	for ip, block := range sm.blockedIPs {
		stats = append(stats, IPStats{
			IP:    ip,
			Count: block.FailedAttempts,
		})
	}

	// Sort by count descending
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Count > stats[j].Count
	})

	// Return top 10
	if len(stats) > 10 {
		stats = stats[:10]
	}

	return stats
}
