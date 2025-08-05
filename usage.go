package kattie

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

// TokenUsage represents token usage for a single request
type TokenUsage struct {
	InputTokens    int       `json:"input_tokens"`
	OutputTokens   int       `json:"output_tokens"`
	TotalTokens    int       `json:"total_tokens"`
	Provider       string    `json:"provider"`
	Model          string    `json:"model"`
	SessionID      string    `json:"session_id"`
	RequestID      string    `json:"request_id"`
	Timestamp      time.Time `json:"timestamp"`
	EstimatedCost  float64   `json:"estimated_cost"`   // in USD
	ResponseTimeMs int64     `json:"response_time_ms"` // response time in milliseconds
}

// SessionUsage represents aggregated usage for a session
type SessionUsage struct {
	SessionID      string                    `json:"session_id"`
	TotalTokens    int                       `json:"total_tokens"`
	InputTokens    int                       `json:"input_tokens"`
	OutputTokens   int                       `json:"output_tokens"`
	RequestCount   int                       `json:"request_count"`
	TotalCost      float64                   `json:"total_cost"`
	ProviderUsage  map[string]*ProviderUsage `json:"provider_usage"`
	FirstRequest   time.Time                 `json:"first_request"`
	LastRequest    time.Time                 `json:"last_request"`
	RequestHistory []TokenUsage              `json:"request_history,omitempty"`
}

// ProviderUsage represents usage breakdown by provider
type ProviderUsage struct {
	Provider      string    `json:"provider"`
	Model         string    `json:"model"`
	TotalTokens   int       `json:"total_tokens"`
	InputTokens   int       `json:"input_tokens"`
	OutputTokens  int       `json:"output_tokens"`
	RequestCount  int       `json:"request_count"`
	TotalCost     float64   `json:"total_cost"`
	LastUsed      time.Time `json:"last_used"`
	AvgResponseMs float64   `json:"avg_response_ms"`
}

// PeriodUsage represents usage for a specific time period (daily, weekly, monthly)
type PeriodUsage struct {
	Period        string                    `json:"period"`      // "2024-01-15", "2024-W03", "2024-01"
	PeriodType    PeriodType                `json:"period_type"` // daily, weekly, monthly
	TotalTokens   int                       `json:"total_tokens"`
	InputTokens   int                       `json:"input_tokens"`
	OutputTokens  int                       `json:"output_tokens"`
	RequestCount  int                       `json:"request_count"`
	SessionCount  int                       `json:"session_count"`
	TotalCost     float64                   `json:"total_cost"`
	ProviderUsage map[string]*ProviderUsage `json:"provider_usage"`
	TopSessions   []string                  `json:"top_sessions,omitempty"`
	CreatedAt     time.Time                 `json:"created_at"`
	UpdatedAt     time.Time                 `json:"updated_at"`
}

// PeriodType represents the type of usage period
type PeriodType string

const (
	PeriodTypeDaily   PeriodType = "daily"
	PeriodTypeWeekly  PeriodType = "weekly"
	PeriodTypeMonthly PeriodType = "monthly"
)

// UsageConfig holds configuration for usage tracking
type UsageConfig struct {
	Enabled               bool          `json:"enabled" yaml:"enabled"`
	TrackSessions         bool          `json:"track_sessions" yaml:"track_sessions"`
	TrackPeriods          bool          `json:"track_periods" yaml:"track_periods"`
	EnabledPeriods        []PeriodType  `json:"enabled_periods" yaml:"enabled_periods"`
	SessionTTL            time.Duration `json:"session_ttl" yaml:"session_ttl"`
	PeriodTTL             time.Duration `json:"period_ttl" yaml:"period_ttl"`
	MaxRequestHistory     int           `json:"max_request_history" yaml:"max_request_history"`
	EnableCostCalculation bool          `json:"enable_cost_calculation" yaml:"enable_cost_calculation"`
	CostAlertThreshold    float64       `json:"cost_alert_threshold" yaml:"cost_alert_threshold"`
	RedisPrefix           string        `json:"redis_prefix" yaml:"redis_prefix"`
}

// DefaultUsageConfig returns a default usage configuration
func DefaultUsageConfig() UsageConfig {
	return UsageConfig{
		Enabled:               true,
		TrackSessions:         true,
		TrackPeriods:          true,
		EnabledPeriods:        []PeriodType{PeriodTypeDaily, PeriodTypeWeekly, PeriodTypeMonthly},
		SessionTTL:            7 * 24 * time.Hour,  // 7 days
		PeriodTTL:             90 * 24 * time.Hour, // 90 days
		MaxRequestHistory:     100,                 // Keep last 100 requests per session
		EnableCostCalculation: true,
		CostAlertThreshold:    10.0, // Alert at $10
		RedisPrefix:           "kattie:usage:",
	}
}

// UsageTracker handles all usage tracking operations
type UsageTracker struct {
	config      UsageConfig
	redisClient *redis.Client
	logger      *zap.Logger
	costRates   map[string]CostRate // Provider cost rates
}

// CostRate represents the cost per 1K tokens for a provider
type CostRate struct {
	Provider        string    `json:"provider"`
	Model           string    `json:"model"`
	InputCostPer1K  float64   `json:"input_cost_per_1k"`  // Cost per 1K input tokens
	OutputCostPer1K float64   `json:"output_cost_per_1k"` // Cost per 1K output tokens
	LastUpdated     time.Time `json:"last_updated"`
}

// Default cost rates (approximate, should be configurable)
var defaultCostRates = map[string]CostRate{
	"deepseek:deepseek-chat": {
		Provider:        "deepseek",
		Model:           "deepseek-chat",
		InputCostPer1K:  0.00014, // $0.14 per 1M tokens = $0.00014 per 1K
		OutputCostPer1K: 0.00028, // $0.28 per 1M tokens = $0.00028 per 1K
		LastUpdated:     time.Now(),
	},
	"openrouter:anthropic/claude-3.5-sonnet": {
		Provider:        "openrouter",
		Model:           "anthropic/claude-3.5-sonnet",
		InputCostPer1K:  0.003, // $3 per 1M tokens = $0.003 per 1K
		OutputCostPer1K: 0.015, // $15 per 1M tokens = $0.015 per 1K
		LastUpdated:     time.Now(),
	},
	"openrouter:openai/gpt-4-turbo": {
		Provider:        "openrouter",
		Model:           "openai/gpt-4-turbo",
		InputCostPer1K:  0.01, // $10 per 1M tokens = $0.01 per 1K
		OutputCostPer1K: 0.03, // $30 per 1M tokens = $0.03 per 1K
		LastUpdated:     time.Now(),
	},
}

// NewUsageTracker creates a new usage tracker
func NewUsageTracker(config UsageConfig, redisClient *redis.Client, logger *zap.Logger) *UsageTracker {
	tracker := &UsageTracker{
		config:      config,
		redisClient: redisClient,
		logger:      logger,
		costRates:   make(map[string]CostRate),
	}

	// Load default cost rates
	for key, rate := range defaultCostRates {
		tracker.costRates[key] = rate
	}

	return tracker
}

// TrackTokenUsage records token usage for a request
func (ut *UsageTracker) TrackTokenUsage(ctx context.Context, usage TokenUsage) error {
	if !ut.config.Enabled {
		return nil
	}

	// Calculate cost if enabled
	if ut.config.EnableCostCalculation {
		usage.EstimatedCost = ut.calculateCost(usage)
	}

	// Set timestamp if not provided
	if usage.Timestamp.IsZero() {
		usage.Timestamp = time.Now()
	}

	// Track session usage
	if ut.config.TrackSessions {
		if err := ut.trackSessionUsage(ctx, usage); err != nil {
			ut.logger.Error("failed to track session usage",
				zap.Error(err), zap.String("session_id", usage.SessionID))
		}
	}

	// Track period usage
	if ut.config.TrackPeriods {
		if err := ut.trackPeriodUsage(ctx, usage); err != nil {
			ut.logger.Error("failed to track period usage",
				zap.Error(err), zap.String("session_id", usage.SessionID))
		}
	}

	// Check cost alerts
	if ut.config.EnableCostCalculation && ut.config.CostAlertThreshold > 0 {
		if err := ut.checkCostAlerts(ctx, usage); err != nil {
			ut.logger.Error("failed to check cost alerts", zap.Error(err))
		}
	}

	ut.logger.Debug("token usage tracked",
		zap.String("session_id", usage.SessionID),
		zap.String("provider", usage.Provider),
		zap.Int("total_tokens", usage.TotalTokens),
		zap.Float64("cost", usage.EstimatedCost))

	return nil
}

// calculateCost calculates the estimated cost for token usage
func (ut *UsageTracker) calculateCost(usage TokenUsage) float64 {
	key := fmt.Sprintf("%s:%s", usage.Provider, usage.Model)
	if rate, exists := ut.costRates[key]; exists {
		inputCost := float64(usage.InputTokens) / 1000.0 * rate.InputCostPer1K
		outputCost := float64(usage.OutputTokens) / 1000.0 * rate.OutputCostPer1K
		return inputCost + outputCost
	}

	// Fallback to average rate if specific rate not found
	avgInputRate := 0.001  // $1 per 1M tokens average
	avgOutputRate := 0.002 // $2 per 1M tokens average
	inputCost := float64(usage.InputTokens) / 1000.0 * avgInputRate
	outputCost := float64(usage.OutputTokens) / 1000.0 * avgOutputRate
	return inputCost + outputCost
}

// Redis key helpers
func (ut *UsageTracker) sessionUsageKey(sessionID string) string {
	return fmt.Sprintf("%ssession:%s", ut.config.RedisPrefix, sessionID)
}

func (ut *UsageTracker) periodUsageKey(periodType PeriodType, period string) string {
	return fmt.Sprintf("%speriod:%s:%s", ut.config.RedisPrefix, periodType, period)
}

func (ut *UsageTracker) alertKey(alertType string) string {
	return fmt.Sprintf("%salert:%s", ut.config.RedisPrefix, alertType)
}

// formatPeriod formats time into period strings
func (ut *UsageTracker) formatPeriod(t time.Time, periodType PeriodType) string {
	switch periodType {
	case PeriodTypeDaily:
		return t.Format("2006-01-02")
	case PeriodTypeWeekly:
		year, week := t.ISOWeek()
		return fmt.Sprintf("%d-W%02d", year, week)
	case PeriodTypeMonthly:
		return t.Format("2006-01")
	default:
		return t.Format("2006-01-02")
	}
}
