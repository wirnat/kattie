package kattie

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

// SpamDetector analyzes content for spam patterns and behavior
type SpamDetector struct {
	config      SecurityConfig
	redisClient *redis.Client
	logger      *zap.Logger

	// Spam detection patterns
	spamPatterns  []*SpamPattern
	contentHashes map[string]*ContentHash
	userBehavior  map[string]*UserSpamBehavior

	// Machine learning features (simplified)
	featureWeights  map[string]float64
	spamKeywords    []string
	suspiciousRegex []*regexp.Regexp
}

// SpamPattern defines patterns for spam detection
type SpamPattern struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Pattern     *regexp.Regexp `json:"-"`
	PatternStr  string         `json:"pattern"`
	Weight      float64        `json:"weight"`
	Category    string         `json:"category"`
	Description string         `json:"description"`
	Enabled     bool           `json:"enabled"`
}

// ContentHash stores hash information for duplicate detection
type ContentHash struct {
	Hash      string    `json:"hash"`
	Content   string    `json:"content"`
	UserID    string    `json:"user_id"`
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`
	Count     int       `json:"count"`
	IPs       []string  `json:"ips"`
}

// UserSpamBehavior tracks spam behavior patterns per user
type UserSpamBehavior struct {
	UserID               string    `json:"user_id"`
	MessageCount         int       `json:"message_count"`
	SpamCount            int       `json:"spam_count"`
	DuplicateCount       int       `json:"duplicate_count"`
	FirstSeen            time.Time `json:"first_seen"`
	LastSeen             time.Time `json:"last_seen"`
	SpamScore            float64   `json:"spam_score"`
	RecentMessages       []string  `json:"recent_messages"`
	MessageFrequency     float64   `json:"message_frequency"`
	AverageMessageLength float64   `json:"average_message_length"`
	UniqueWordsRatio     float64   `json:"unique_words_ratio"`
}

// SpamAnalysisResult contains the results of spam analysis
type SpamAnalysisResult struct {
	SpamScore        float64            `json:"spam_score"`
	IsSpam           bool               `json:"is_spam"`
	IsDuplicate      bool               `json:"is_duplicate"`
	Confidence       float64            `json:"confidence"`
	DetectedPatterns []string           `json:"detected_patterns"`
	Features         map[string]float64 `json:"features"`
	UserBehavior     *UserSpamBehavior  `json:"user_behavior"`
	Reasons          []string           `json:"reasons"`
	Recommendations  []string           `json:"recommendations"`
}

// NewSpamDetector creates a new spam detector
func NewSpamDetector(config SecurityConfig, redisClient *redis.Client, logger *zap.Logger) *SpamDetector {
	detector := &SpamDetector{
		config:         config,
		redisClient:    redisClient,
		logger:         logger,
		contentHashes:  make(map[string]*ContentHash),
		userBehavior:   make(map[string]*UserSpamBehavior),
		featureWeights: make(map[string]float64),
	}

	detector.initializeSpamPatterns()
	detector.initializeFeatureWeights()
	detector.initializeSpamKeywords()

	return detector
}

// AnalyzeContent performs comprehensive spam analysis on content
func (sd *SpamDetector) AnalyzeContent(ctx context.Context, content, userID string) (float64, error) {
	result, err := sd.PerformFullAnalysis(ctx, content, userID, "")
	if err != nil {
		return 0, err
	}
	return result.SpamScore, nil
}

// PerformFullAnalysis performs comprehensive spam analysis
func (sd *SpamDetector) PerformFullAnalysis(ctx context.Context, content, userID, clientIP string) (*SpamAnalysisResult, error) {
	result := &SpamAnalysisResult{
		Features:         make(map[string]float64),
		DetectedPatterns: make([]string, 0),
		Reasons:          make([]string, 0),
		Recommendations:  make([]string, 0),
	}

	// 1. Content-based analysis
	contentScore := sd.analyzeContentFeatures(content, result)

	// 2. Pattern matching
	patternScore := sd.analyzePatterns(content, result)

	// 3. Duplicate detection
	duplicateScore := sd.analyzeDuplicates(content, userID, clientIP, result)

	// 4. User behavior analysis
	behaviorScore := sd.analyzeUserBehavior(content, userID, result)

	// 5. Frequency analysis
	frequencyScore := sd.analyzeFrequency(userID, result)

	// Calculate weighted final score
	weights := map[string]float64{
		"content":   0.25,
		"pattern":   0.30,
		"duplicate": 0.20,
		"behavior":  0.15,
		"frequency": 0.10,
	}

	finalScore := (contentScore * weights["content"]) +
		(patternScore * weights["pattern"]) +
		(duplicateScore * weights["duplicate"]) +
		(behaviorScore * weights["behavior"]) +
		(frequencyScore * weights["frequency"])

	result.SpamScore = math.Min(finalScore, 1.0)
	result.IsSpam = result.SpamScore >= sd.config.SpamScoreThreshold
	result.Confidence = sd.calculateConfidence(result)

	// Generate recommendations
	sd.generateRecommendations(result)

	// Update user behavior tracking
	sd.updateUserBehavior(userID, content, clientIP, result)

	// Log high-confidence spam detection
	if result.IsSpam && result.Confidence > 0.8 {
		sd.logger.Warn("spam detected",
			zap.String("user_id", userID),
			zap.Float64("spam_score", result.SpamScore),
			zap.Float64("confidence", result.Confidence),
			zap.Strings("patterns", result.DetectedPatterns))
	}

	return result, nil
}

// analyzeContentFeatures analyzes basic content features
func (sd *SpamDetector) analyzeContentFeatures(content string, result *SpamAnalysisResult) float64 {
	score := 0.0

	// Length analysis
	length := len(content)
	result.Features["content_length"] = float64(length)

	if length < 5 {
		score += 0.3
		result.Reasons = append(result.Reasons, "Content too short")
	}
	if length > 1000 {
		score += 0.2
		result.Reasons = append(result.Reasons, "Content unusually long")
	}

	// Character analysis
	uppercaseCount := 0
	digitCount := 0
	specialCharCount := 0

	for _, char := range content {
		if char >= 'A' && char <= 'Z' {
			uppercaseCount++
		} else if char >= '0' && char <= '9' {
			digitCount++
		} else if !((char >= 'a' && char <= 'z') || char == ' ') {
			specialCharCount++
		}
	}

	// Excessive uppercase
	uppercaseRatio := float64(uppercaseCount) / float64(length)
	result.Features["uppercase_ratio"] = uppercaseRatio
	if uppercaseRatio > 0.7 {
		score += 0.4
		result.Reasons = append(result.Reasons, "Excessive uppercase characters")
	}

	// Excessive special characters
	specialCharRatio := float64(specialCharCount) / float64(length)
	result.Features["special_char_ratio"] = specialCharRatio
	if specialCharRatio > 0.3 {
		score += 0.3
		result.Reasons = append(result.Reasons, "Excessive special characters")
	}

	// Repetitive characters
	repetitiveScore := sd.analyzeRepetitivePatterns(content)
	result.Features["repetitive_score"] = repetitiveScore
	if repetitiveScore > 0.5 {
		score += repetitiveScore * 0.4
		result.Reasons = append(result.Reasons, "Repetitive character patterns")
	}

	// Word analysis
	words := strings.Fields(strings.ToLower(content))
	if len(words) > 0 {
		avgWordLength := float64(length) / float64(len(words))
		result.Features["avg_word_length"] = avgWordLength

		// Very short or very long average word length is suspicious
		if avgWordLength < 2 || avgWordLength > 15 {
			score += 0.2
			result.Reasons = append(result.Reasons, "Unusual word length patterns")
		}

		// Unique words ratio
		uniqueWords := make(map[string]bool)
		for _, word := range words {
			uniqueWords[word] = true
		}
		uniqueRatio := float64(len(uniqueWords)) / float64(len(words))
		result.Features["unique_words_ratio"] = uniqueRatio

		if uniqueRatio < 0.3 {
			score += 0.3
			result.Reasons = append(result.Reasons, "Low unique words ratio")
		}
	}

	// Keyword analysis
	keywordScore := sd.analyzeSpamKeywords(content)
	result.Features["keyword_score"] = keywordScore
	score += keywordScore * 0.5

	return math.Min(score, 1.0)
}

// analyzePatterns checks for spam patterns
func (sd *SpamDetector) analyzePatterns(content string, result *SpamAnalysisResult) float64 {
	score := 0.0

	for _, pattern := range sd.spamPatterns {
		if !pattern.Enabled {
			continue
		}

		if pattern.Pattern.MatchString(content) {
			score += pattern.Weight
			result.DetectedPatterns = append(result.DetectedPatterns, pattern.Name)
			result.Reasons = append(result.Reasons, fmt.Sprintf("Matched pattern: %s", pattern.Name))
		}
	}

	return math.Min(score, 1.0)
}

// analyzeDuplicates checks for duplicate content
func (sd *SpamDetector) analyzeDuplicates(content, userID, clientIP string, result *SpamAnalysisResult) float64 {
	// Generate content hash
	hash := sd.generateContentHash(content)

	// Check if content exists
	if existing, exists := sd.contentHashes[hash]; exists {
		existing.Count++
		existing.LastSeen = time.Now()

		// Add IP if not already present
		ipExists := false
		for _, ip := range existing.IPs {
			if ip == clientIP {
				ipExists = true
				break
			}
		}
		if !ipExists && clientIP != "" {
			existing.IPs = append(existing.IPs, clientIP)
		}

		result.IsDuplicate = true

		// Check if it's from the same user recently
		if existing.UserID == userID && time.Since(existing.LastSeen) < sd.config.DuplicateWindowSize {
			result.Reasons = append(result.Reasons, "Recent duplicate content from same user")
			return 0.8
		}

		// Check if it's from different users (potential spam campaign)
		if existing.UserID != userID {
			result.Reasons = append(result.Reasons, "Duplicate content from different users")
			return 0.6
		}

		// Frequent duplicates
		if existing.Count > 5 {
			result.Reasons = append(result.Reasons, "Frequently duplicated content")
			return 0.7
		}

		return 0.3
	} else {
		// Store new content hash
		sd.contentHashes[hash] = &ContentHash{
			Hash:      hash,
			Content:   content,
			UserID:    userID,
			FirstSeen: time.Now(),
			LastSeen:  time.Now(),
			Count:     1,
			IPs:       []string{clientIP},
		}
	}

	return 0.0
}

// analyzeUserBehavior analyzes user behavior patterns
func (sd *SpamDetector) analyzeUserBehavior(content, userID string, result *SpamAnalysisResult) float64 {
	if userID == "" {
		return 0.0
	}

	behavior, exists := sd.userBehavior[userID]
	if !exists {
		// New user, create behavior record
		sd.userBehavior[userID] = &UserSpamBehavior{
			UserID:         userID,
			MessageCount:   1,
			FirstSeen:      time.Now(),
			LastSeen:       time.Now(),
			RecentMessages: []string{content},
		}
		return 0.0
	}

	// Update behavior
	behavior.MessageCount++
	behavior.LastSeen = time.Now()

	// Add to recent messages (keep last 10)
	behavior.RecentMessages = append(behavior.RecentMessages, content)
	if len(behavior.RecentMessages) > 10 {
		behavior.RecentMessages = behavior.RecentMessages[1:]
	}

	// Calculate spam ratio
	spamRatio := float64(behavior.SpamCount) / float64(behavior.MessageCount)
	behavior.SpamScore = spamRatio

	result.UserBehavior = behavior

	// Analyze patterns
	score := 0.0

	// High spam ratio
	if spamRatio > 0.5 {
		score += 0.6
		result.Reasons = append(result.Reasons, "User has high spam ratio")
	}

	// Frequent duplicates
	duplicateRatio := float64(behavior.DuplicateCount) / float64(behavior.MessageCount)
	if duplicateRatio > 0.3 {
		score += 0.4
		result.Reasons = append(result.Reasons, "User frequently sends duplicates")
	}

	// Message frequency analysis
	if behavior.MessageCount > 1 {
		duration := time.Since(behavior.FirstSeen)
		frequency := float64(behavior.MessageCount) / duration.Hours()
		behavior.MessageFrequency = frequency

		// Very high frequency is suspicious
		if frequency > 10 { // More than 10 messages per hour
			score += 0.5
			result.Reasons = append(result.Reasons, "Unusually high message frequency")
		}
	}

	return math.Min(score, 1.0)
}

// analyzeFrequency analyzes message frequency patterns
func (sd *SpamDetector) analyzeFrequency(userID string, result *SpamAnalysisResult) float64 {
	// This would typically check Redis for recent message timestamps
	// For now, we'll use a simplified approach based on user behavior

	if behavior, exists := sd.userBehavior[userID]; exists {
		if behavior.MessageFrequency > 20 {
			result.Reasons = append(result.Reasons, "Extremely high message frequency")
			return 0.8
		}
		if behavior.MessageFrequency > 10 {
			result.Reasons = append(result.Reasons, "High message frequency")
			return 0.4
		}
	}

	return 0.0
}

// Helper methods

// generateContentHash generates a hash for content similarity detection
func (sd *SpamDetector) generateContentHash(content string) string {
	// Normalize content
	normalized := strings.ToLower(strings.TrimSpace(content))
	normalized = regexp.MustCompile(`\s+`).ReplaceAllString(normalized, " ")

	// Generate hash
	h := sha256.New()
	h.Write([]byte(normalized))
	return fmt.Sprintf("%x", h.Sum(nil))
}

// analyzeRepetitivePatterns detects repetitive character or word patterns
func (sd *SpamDetector) analyzeRepetitivePatterns(content string) float64 {
	if len(content) < 10 {
		return 0.0
	}

	score := 0.0

	// Check for repeated characters
	charCounts := make(map[rune]int)
	for _, char := range content {
		charCounts[char]++
	}

	maxCharCount := 0
	for _, count := range charCounts {
		if count > maxCharCount {
			maxCharCount = count
		}
	}

	charRepetitionRatio := float64(maxCharCount) / float64(len(content))
	if charRepetitionRatio > 0.3 {
		score += charRepetitionRatio
	}

	// Check for repeated substrings
	words := strings.Fields(content)
	if len(words) > 1 {
		wordCounts := make(map[string]int)
		for _, word := range words {
			wordCounts[strings.ToLower(word)]++
		}

		maxWordCount := 0
		for _, count := range wordCounts {
			if count > maxWordCount {
				maxWordCount = count
			}
		}

		wordRepetitionRatio := float64(maxWordCount) / float64(len(words))
		if wordRepetitionRatio > 0.5 {
			score += wordRepetitionRatio * 0.5
		}
	}

	return math.Min(score, 1.0)
}

// analyzeSpamKeywords checks for spam-related keywords
func (sd *SpamDetector) analyzeSpamKeywords(content string) float64 {
	contentLower := strings.ToLower(content)
	score := 0.0
	keywordCount := 0

	for _, keyword := range sd.spamKeywords {
		if strings.Contains(contentLower, keyword) {
			keywordCount++
		}
	}

	if keywordCount > 0 {
		score = float64(keywordCount) * 0.1
	}

	return math.Min(score, 1.0)
}

// calculateConfidence calculates confidence level of spam detection
func (sd *SpamDetector) calculateConfidence(result *SpamAnalysisResult) float64 {
	confidence := 0.0

	// Base confidence from score
	confidence += result.SpamScore * 0.4

	// Confidence from number of detected patterns
	patternConfidence := float64(len(result.DetectedPatterns)) * 0.1
	confidence += math.Min(patternConfidence, 0.3)

	// Confidence from duplicate detection
	if result.IsDuplicate {
		confidence += 0.2
	}

	// Confidence from user behavior
	if result.UserBehavior != nil && result.UserBehavior.SpamScore > 0.3 {
		confidence += 0.1
	}

	return math.Min(confidence, 1.0)
}

// generateRecommendations generates recommendations based on analysis
func (sd *SpamDetector) generateRecommendations(result *SpamAnalysisResult) {
	if result.SpamScore > 0.8 {
		result.Recommendations = append(result.Recommendations, "Block user immediately")
		result.Recommendations = append(result.Recommendations, "Review recent messages from this user")
	} else if result.SpamScore > 0.6 {
		result.Recommendations = append(result.Recommendations, "Flag for manual review")
		result.Recommendations = append(result.Recommendations, "Increase monitoring for this user")
	} else if result.SpamScore > 0.4 {
		result.Recommendations = append(result.Recommendations, "Monitor user behavior")
	}

	if result.IsDuplicate {
		result.Recommendations = append(result.Recommendations, "Check for spam campaigns")
	}

	if len(result.DetectedPatterns) > 2 {
		result.Recommendations = append(result.Recommendations, "Review threat patterns")
	}
}

// updateUserBehavior updates user behavior tracking
func (sd *SpamDetector) updateUserBehavior(userID, content, clientIP string, result *SpamAnalysisResult) {
	if userID == "" {
		return
	}

	behavior := sd.userBehavior[userID]
	if behavior == nil {
		return
	}

	// Update spam count if detected as spam
	if result.IsSpam {
		behavior.SpamCount++
	}

	// Update duplicate count
	if result.IsDuplicate {
		behavior.DuplicateCount++
	}

	// Calculate average message length
	totalLength := 0
	for _, msg := range behavior.RecentMessages {
		totalLength += len(msg)
	}
	behavior.AverageMessageLength = float64(totalLength) / float64(len(behavior.RecentMessages))

	// Store in Redis for persistence
	sd.storeUserBehaviorInRedis(behavior)
}

// storeUserBehaviorInRedis stores user behavior in Redis
func (sd *SpamDetector) storeUserBehaviorInRedis(behavior *UserSpamBehavior) {
	if sd.redisClient == nil {
		return
	}

	key := sd.config.RedisPrefix + "spam:behavior:" + behavior.UserID
	data, _ := json.Marshal(behavior)
	sd.redisClient.Set(context.Background(), key, data, 7*24*time.Hour) // Keep for 7 days
}

// initializeSpamPatterns initializes spam detection patterns
func (sd *SpamDetector) initializeSpamPatterns() {
	patterns := []*SpamPattern{
		{
			ID:          "excessive_links",
			Name:        "Excessive Links",
			PatternStr:  `(https?://[^\s]+.*){3,}`,
			Weight:      0.7,
			Category:    "link_spam",
			Description: "Multiple links in content",
			Enabled:     true,
		},
		{
			ID:          "promotional_keywords",
			Name:        "Promotional Keywords",
			PatternStr:  `(?i)(buy now|click here|limited time|special offer|discount|sale|free|win|prize|lottery|casino)`,
			Weight:      0.4,
			Category:    "promotional",
			Description: "Promotional/marketing keywords",
			Enabled:     true,
		},
		{
			ID:          "excessive_caps",
			Name:        "Excessive Caps",
			PatternStr:  `[A-Z]{10,}`,
			Weight:      0.3,
			Category:    "formatting",
			Description: "Excessive capital letters",
			Enabled:     true,
		},
		{
			ID:          "contact_info_spam",
			Name:        "Contact Info Spam",
			PatternStr:  `(?i)(call now|contact us|phone|email|whatsapp|telegram).*\d{3,}`,
			Weight:      0.6,
			Category:    "contact_spam",
			Description: "Unsolicited contact information",
			Enabled:     true,
		},
		{
			ID:          "repetitive_words",
			Name:        "Repetitive Words",
			PatternStr:  `(\w+)\s+\1\s+\1`,
			Weight:      0.5,
			Category:    "repetitive",
			Description: "Same word repeated multiple times",
			Enabled:     false, // Disable due to Go regex limitations with backreferences
		},
	}

	for _, pattern := range patterns {
		compiled, err := regexp.Compile(pattern.PatternStr)
		if err != nil {
			sd.logger.Error("failed to compile spam pattern",
				zap.String("pattern_id", pattern.ID),
				zap.Error(err))
			continue
		}
		pattern.Pattern = compiled
		sd.spamPatterns = append(sd.spamPatterns, pattern)
	}

	sd.logger.Info("loaded spam patterns", zap.Int("count", len(sd.spamPatterns)))
}

// initializeFeatureWeights initializes ML feature weights
func (sd *SpamDetector) initializeFeatureWeights() {
	sd.featureWeights = map[string]float64{
		"content_length":     0.1,
		"uppercase_ratio":    0.15,
		"special_char_ratio": 0.1,
		"repetitive_score":   0.2,
		"avg_word_length":    0.1,
		"unique_words_ratio": 0.15,
		"keyword_score":      0.2,
	}
}

// initializeSpamKeywords initializes spam-related keywords
func (sd *SpamDetector) initializeSpamKeywords() {
	sd.spamKeywords = []string{
		"spam", "scam", "phishing", "fraud", "fake", "virus", "malware",
		"bitcoin", "cryptocurrency", "investment", "money", "cash", "profit",
		"winner", "congratulations", "claim", "reward", "bonus", "gift",
		"urgent", "immediate", "act now", "limited", "exclusive", "secret",
		"guarantee", "risk-free", "no obligation", "free trial", "sample",
		"earn money", "work from home", "get rich", "financial freedom",
	}
}
