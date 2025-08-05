package kattie

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

// IPReputationSystem manages IP address reputation scoring and tracking
type IPReputationSystem struct {
	config      SecurityConfig
	redisClient *redis.Client
	logger      *zap.Logger

	// IP reputation data
	ipReputation map[string]*IPReputation

	// Known threat feeds (simplified - in production would integrate with external feeds)
	knownThreatIPs map[string]*ThreatIP

	// Geolocation data (simplified)
	suspiciousCountries []string

	// Tor exit nodes and proxy detection (simplified)
	torExitNodes  map[string]bool
	proxyNetworks []string
}

// IPReputation holds reputation information for an IP address
type IPReputation struct {
	IP                string               `json:"ip"`
	Score             float64              `json:"score"` // 0.0 = bad, 1.0 = good
	FirstSeen         time.Time            `json:"first_seen"`
	LastSeen          time.Time            `json:"last_seen"`
	RequestCount      int                  `json:"request_count"`
	BlockCount        int                  `json:"block_count"`
	SpamCount         int                  `json:"spam_count"`
	ThreatCount       int                  `json:"threat_count"`
	Countries         []string             `json:"countries"`
	ASN               string               `json:"asn,omitempty"`
	Organization      string               `json:"organization,omitempty"`
	IsTor             bool                 `json:"is_tor"`
	IsProxy           bool                 `json:"is_proxy"`
	IsDatacenter      bool                 `json:"is_datacenter"`
	Incidents         []SecurityIncident   `json:"incidents"`
	Tags              []string             `json:"tags"`
	LastIncidentType  string               `json:"last_incident_type"`
	ReputationHistory []ReputationSnapshot `json:"reputation_history"`
}

// ThreatIP represents a known threat IP from external feeds
type ThreatIP struct {
	IP          string    `json:"ip"`
	ThreatType  string    `json:"threat_type"`
	Confidence  float64   `json:"confidence"`
	Source      string    `json:"source"`
	Description string    `json:"description"`
	FirstSeen   time.Time `json:"first_seen"`
	LastSeen    time.Time `json:"last_seen"`
}

// SecurityIncident represents a security incident involving an IP
type SecurityIncident struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Severity    string                 `json:"severity"`
	Description string                 `json:"description"`
	Timestamp   time.Time              `json:"timestamp"`
	Details     map[string]interface{} `json:"details,omitempty"`
}

// ReputationSnapshot captures reputation at a point in time
type ReputationSnapshot struct {
	Timestamp time.Time `json:"timestamp"`
	Score     float64   `json:"score"`
	Reason    string    `json:"reason"`
}

// ThreatAnalyzer analyzes requests for threat patterns and behaviors
type ThreatAnalyzer struct {
	config      SecurityConfig
	redisClient *redis.Client
	logger      *zap.Logger

	// Analysis engines
	patternMatcher   *PatternMatcher
	behaviorAnalyzer *BehaviorAnalyzer
	anomalyDetector  *AnomalyDetector
}

// PatternMatcher matches content against threat patterns
type PatternMatcher struct {
	patterns []*ThreatPattern
}

// BehaviorAnalyzer analyzes behavioral patterns
type BehaviorAnalyzer struct {
	userProfiles map[string]*UserProfile
}

// UserProfile tracks user behavior for anomaly detection
type UserProfile struct {
	UserID         string            `json:"user_id"`
	NormalBehavior *BehaviorBaseline `json:"normal_behavior"`
	RecentBehavior *BehaviorMetrics  `json:"recent_behavior"`
	AnomalyScore   float64           `json:"anomaly_score"`
	LastUpdated    time.Time         `json:"last_updated"`
}

// BehaviorBaseline represents normal behavior patterns
type BehaviorBaseline struct {
	AvgRequestsPerHour   float64  `json:"avg_requests_per_hour"`
	AvgMessageLength     float64  `json:"avg_message_length"`
	CommonIntents        []string `json:"common_intents"`
	CommonTimeRanges     []string `json:"common_time_ranges"`
	TypicalSessionLength float64  `json:"typical_session_length"`
}

// BehaviorMetrics represents current behavior metrics
type BehaviorMetrics struct {
	RequestsLastHour     int       `json:"requests_last_hour"`
	AvgMessageLength     float64   `json:"avg_message_length"`
	IntentsUsed          []string  `json:"intents_used"`
	CurrentSessionLength float64   `json:"current_session_length"`
	TimeOfDay            string    `json:"time_of_day"`
	LastActivity         time.Time `json:"last_activity"`
}

// AnomalyDetector detects anomalous behavior patterns
type AnomalyDetector struct {
	baselineThreshold float64
	anomalyThreshold  float64
}

// HoneypotSystem manages honeypot traps and fraud detection
type HoneypotSystem struct {
	config      SecurityConfig
	redisClient *redis.Client
	logger      *zap.Logger

	// Honeypot traps
	honeyIntents map[string]*HoneyIntent
	honeyTokens  map[string]*HoneyToken
	trapTriggers map[string]*TrapTrigger

	// Fraud detection
	fraudPatterns []*FraudPattern
}

// HoneyIntent represents a honeypot intent designed to catch malicious actors
type HoneyIntent struct {
	Code          string    `json:"code"`
	Description   string    `json:"description"`
	TrapType      string    `json:"trap_type"`
	Enabled       bool      `json:"enabled"`
	TriggerCount  int       `json:"trigger_count"`
	LastTriggered time.Time `json:"last_triggered"`
}

// HoneyToken represents a token designed to detect unauthorized access
type HoneyToken struct {
	Token       string    `json:"token"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	AccessCount int       `json:"access_count"`
	LastAccess  time.Time `json:"last_access"`
}

// TrapTrigger represents a triggered honeypot trap
type TrapTrigger struct {
	ID        string                 `json:"id"`
	TrapType  string                 `json:"trap_type"`
	ClientIP  string                 `json:"client_ip"`
	UserID    string                 `json:"user_id"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details"`
}

// FraudPattern represents patterns for fraud detection
type FraudPattern struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Pattern     string  `json:"pattern"`
	Weight      float64 `json:"weight"`
	Description string  `json:"description"`
	Enabled     bool    `json:"enabled"`
}

// NewIPReputationSystem creates a new IP reputation system
func NewIPReputationSystem(config SecurityConfig, redisClient *redis.Client, logger *zap.Logger) *IPReputationSystem {
	system := &IPReputationSystem{
		config:              config,
		redisClient:         redisClient,
		logger:              logger,
		ipReputation:        make(map[string]*IPReputation),
		knownThreatIPs:      make(map[string]*ThreatIP),
		torExitNodes:        make(map[string]bool),
		suspiciousCountries: []string{"CN", "RU", "KP", "IR"},    // Simplified example
		proxyNetworks:       []string{"10.", "172.", "192.168."}, // Private networks
	}

	// Initialize with some known threat IPs (in production, load from threat feeds)
	system.initializeKnownThreats()

	return system
}

// GetReputationScore gets the reputation score for an IP address
func (irs *IPReputationSystem) GetReputationScore(ip string) float64 {
	if reputation, exists := irs.ipReputation[ip]; exists {
		return reputation.Score
	}

	// New IP, calculate initial reputation
	return irs.calculateInitialReputation(ip)
}

// UpdateReputation updates the reputation of an IP address based on an incident
func (irs *IPReputationSystem) UpdateReputation(ip, incidentType, severity string, details map[string]interface{}) {
	reputation := irs.getOrCreateReputation(ip)

	// Create incident
	incident := SecurityIncident{
		ID:          fmt.Sprintf("inc_%d", time.Now().UnixNano()),
		Type:        incidentType,
		Severity:    severity,
		Description: fmt.Sprintf("%s incident from IP %s", incidentType, ip),
		Timestamp:   time.Now(),
		Details:     details,
	}

	reputation.Incidents = append(reputation.Incidents, incident)
	reputation.LastIncidentType = incidentType
	reputation.LastSeen = time.Now()

	// Update counters based on incident type
	switch incidentType {
	case "SPAM_DETECTED":
		reputation.SpamCount++
	case "THREAT_DETECTED":
		reputation.ThreatCount++
	case "IP_BLOCKED":
		reputation.BlockCount++
	}

	// Recalculate reputation score
	oldScore := reputation.Score
	reputation.Score = irs.calculateReputationScore(reputation)

	// Record reputation change
	if math.Abs(oldScore-reputation.Score) > 0.1 {
		reputation.ReputationHistory = append(reputation.ReputationHistory, ReputationSnapshot{
			Timestamp: time.Now(),
			Score:     reputation.Score,
			Reason:    fmt.Sprintf("%s incident", incidentType),
		})
	}

	// Store in Redis
	irs.storeReputationInRedis(reputation)

	irs.logger.Info("reputation updated",
		zap.String("ip", ip),
		zap.String("incident", incidentType),
		zap.Float64("old_score", oldScore),
		zap.Float64("new_score", reputation.Score))
}

// calculateInitialReputation calculates initial reputation for a new IP
func (irs *IPReputationSystem) calculateInitialReputation(ip string) float64 {
	score := 0.5 // Neutral starting point

	// Check against known threat feeds
	if threat, exists := irs.knownThreatIPs[ip]; exists {
		score = math.Max(0.0, score-(threat.Confidence*0.8))
		irs.logger.Warn("known threat IP detected",
			zap.String("ip", ip),
			zap.String("threat_type", threat.ThreatType),
			zap.Float64("confidence", threat.Confidence))
	}

	// Check if it's a Tor exit node
	if irs.torExitNodes[ip] {
		score = math.Max(0.0, score-0.3)
	}

	// Check for proxy/datacenter
	if irs.isDatacenterIP(ip) {
		score = math.Max(0.0, score-0.2)
	}

	// Geolocation checks (simplified)
	if irs.isSuspiciousLocation(ip) {
		score = math.Max(0.0, score-0.1)
	}

	return score
}

// calculateReputationScore calculates reputation based on historical data
func (irs *IPReputationSystem) calculateReputationScore(reputation *IPReputation) float64 {
	baseScore := 0.5

	// Factor in request/incident ratio
	if reputation.RequestCount > 0 {
		incidentRatio := float64(reputation.SpamCount+reputation.ThreatCount+reputation.BlockCount) / float64(reputation.RequestCount)
		baseScore = math.Max(0.0, baseScore-(incidentRatio*0.6))
	}

	// Recent incident penalty
	if !reputation.LastSeen.IsZero() && time.Since(reputation.LastSeen) < 24*time.Hour {
		baseScore = math.Max(0.0, baseScore-0.2)
	}

	// Threat type penalties
	if reputation.ThreatCount > 0 {
		baseScore = math.Max(0.0, baseScore-0.3)
	}

	if reputation.SpamCount > 3 {
		baseScore = math.Max(0.0, baseScore-0.4)
	}

	if reputation.BlockCount > 0 {
		baseScore = math.Max(0.0, baseScore-0.5)
	}

	// Age factor - older IPs with good behavior get bonus
	if reputation.RequestCount > 100 && len(reputation.Incidents) == 0 {
		age := time.Since(reputation.FirstSeen)
		if age > 30*24*time.Hour { // 30 days
			baseScore = math.Min(1.0, baseScore+0.2)
		}
	}

	return baseScore
}

// getOrCreateReputation gets existing reputation or creates new one
func (irs *IPReputationSystem) getOrCreateReputation(ip string) *IPReputation {
	if reputation, exists := irs.ipReputation[ip]; exists {
		return reputation
	}

	reputation := &IPReputation{
		IP:                ip,
		Score:             irs.calculateInitialReputation(ip),
		FirstSeen:         time.Now(),
		LastSeen:          time.Now(),
		RequestCount:      1,
		Incidents:         make([]SecurityIncident, 0),
		Tags:              make([]string, 0),
		ReputationHistory: make([]ReputationSnapshot, 0),
	}

	// Set additional properties
	reputation.IsTor = irs.torExitNodes[ip]
	reputation.IsProxy = irs.isProxyIP(ip)
	reputation.IsDatacenter = irs.isDatacenterIP(ip)

	irs.ipReputation[ip] = reputation
	return reputation
}

// Helper methods for IP classification
func (irs *IPReputationSystem) isDatacenterIP(ip string) bool {
	// Simplified datacenter detection
	// In production, this would check against datacenter IP ranges
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}

	// Check common datacenter ranges (simplified)
	datacenterRanges := []string{
		"104.16.0.0/12", // Cloudflare
		"13.107.0.0/16", // Microsoft
		"52.0.0.0/8",    // AWS
	}

	for _, cidr := range datacenterRanges {
		_, network, err := net.ParseCIDR(cidr)
		if err == nil && network.Contains(parsed) {
			return true
		}
	}

	return false
}

func (irs *IPReputationSystem) isProxyIP(ip string) bool {
	// Simplified proxy detection
	for _, prefix := range irs.proxyNetworks {
		if strings.HasPrefix(ip, prefix) {
			return true
		}
	}
	return false
}

func (irs *IPReputationSystem) isSuspiciousLocation(ip string) bool {
	// Simplified geolocation check
	// In production, this would use a geolocation service
	return false
}

// initializeKnownThreats initializes known threat IPs
func (irs *IPReputationSystem) initializeKnownThreats() {
	// Example threat IPs (normally loaded from threat feeds)
	threats := []*ThreatIP{
		{
			IP:          "192.168.1.100",
			ThreatType:  "malware",
			Confidence:  0.9,
			Source:      "internal_detection",
			Description: "Known malware C&C server",
			FirstSeen:   time.Now().Add(-24 * time.Hour),
			LastSeen:    time.Now(),
		},
	}

	for _, threat := range threats {
		irs.knownThreatIPs[threat.IP] = threat
	}

	irs.logger.Info("loaded known threats", zap.Int("count", len(threats)))
}

// storeReputationInRedis stores reputation data in Redis
func (irs *IPReputationSystem) storeReputationInRedis(reputation *IPReputation) {
	if irs.redisClient == nil {
		return
	}

	key := irs.config.RedisPrefix + "reputation:" + reputation.IP
	data, _ := json.Marshal(reputation)
	irs.redisClient.Set(context.Background(), key, data, 30*24*time.Hour) // Keep for 30 days
}

// NewThreatAnalyzer creates a new threat analyzer
func NewThreatAnalyzer(config SecurityConfig, redisClient *redis.Client, logger *zap.Logger) *ThreatAnalyzer {
	return &ThreatAnalyzer{
		config:           config,
		redisClient:      redisClient,
		logger:           logger,
		patternMatcher:   NewPatternMatcher(),
		behaviorAnalyzer: NewBehaviorAnalyzer(),
		anomalyDetector:  NewAnomalyDetector(),
	}
}

// AnalyzeRequest analyzes a request for threats
func (ta *ThreatAnalyzer) AnalyzeRequest(ctx context.Context, secCtx *SecurityContext) (float64, []string, error) {
	threatScore := 0.0
	detectedPatterns := make([]string, 0)

	// Pattern-based analysis
	patternScore, patterns := ta.patternMatcher.AnalyzePatterns(secCtx.RequestContent)
	threatScore += patternScore * 0.4
	detectedPatterns = append(detectedPatterns, patterns...)

	// Behavior analysis
	behaviorScore := ta.behaviorAnalyzer.AnalyzeBehavior(secCtx)
	threatScore += behaviorScore * 0.3

	// Anomaly detection
	anomalyScore := ta.anomalyDetector.DetectAnomalies(secCtx)
	threatScore += anomalyScore * 0.3

	// Cap at 1.0
	threatScore = math.Min(threatScore, 1.0)

	return threatScore, detectedPatterns, nil
}

// Pattern matcher implementation
func NewPatternMatcher() *PatternMatcher {
	return &PatternMatcher{
		patterns: make([]*ThreatPattern, 0),
	}
}

func (pm *PatternMatcher) AnalyzePatterns(content string) (float64, []string) {
	// This would analyze content against threat patterns
	// Simplified implementation
	return 0.0, []string{}
}

// Behavior analyzer implementation
func NewBehaviorAnalyzer() *BehaviorAnalyzer {
	return &BehaviorAnalyzer{
		userProfiles: make(map[string]*UserProfile),
	}
}

func (ba *BehaviorAnalyzer) AnalyzeBehavior(secCtx *SecurityContext) float64 {
	// This would analyze user behavior patterns
	// Simplified implementation
	return 0.0
}

// Anomaly detector implementation
func NewAnomalyDetector() *AnomalyDetector {
	return &AnomalyDetector{
		baselineThreshold: 0.3,
		anomalyThreshold:  0.7,
	}
}

func (ad *AnomalyDetector) DetectAnomalies(secCtx *SecurityContext) float64 {
	// This would detect behavioral anomalies
	// Simplified implementation
	return 0.0
}

// NewHoneypotSystem creates a new honeypot system
func NewHoneypotSystem(config SecurityConfig, redisClient *redis.Client, logger *zap.Logger) *HoneypotSystem {
	system := &HoneypotSystem{
		config:        config,
		redisClient:   redisClient,
		logger:        logger,
		honeyIntents:  make(map[string]*HoneyIntent),
		honeyTokens:   make(map[string]*HoneyToken),
		trapTriggers:  make(map[string]*TrapTrigger),
		fraudPatterns: make([]*FraudPattern, 0),
	}

	system.initializeHoneypots()
	return system
}

// ShouldTrigger determines if a honeypot should be triggered
func (hs *HoneypotSystem) ShouldTrigger(secCtx *SecurityContext) bool {
	// Check for suspicious patterns that should trigger honeypots
	// Simplified implementation
	return secCtx.ThreatScore > 0.8 || secCtx.SpamScore > 0.8
}

// initializeHoneypots initializes honeypot traps
func (hs *HoneypotSystem) initializeHoneypots() {
	// Initialize honey intents
	honeyIntents := []*HoneyIntent{
		{
			Code:        "admin_access",
			Description: "Fake admin access intent",
			TrapType:    "privilege_escalation",
			Enabled:     true,
		},
		{
			Code:        "system_info",
			Description: "Fake system information intent",
			TrapType:    "reconnaissance",
			Enabled:     true,
		},
	}

	for _, intent := range honeyIntents {
		hs.honeyIntents[intent.Code] = intent
	}

	// Initialize honey tokens
	honeyTokens := []*HoneyToken{
		{
			Token:       "fake_admin_token_123456",
			Description: "Fake admin token",
			CreatedAt:   time.Now(),
		},
	}

	for _, token := range honeyTokens {
		hs.honeyTokens[token.Token] = token
	}

	hs.logger.Info("initialized honeypots",
		zap.Int("intents", len(honeyIntents)),
		zap.Int("tokens", len(honeyTokens)))
}
