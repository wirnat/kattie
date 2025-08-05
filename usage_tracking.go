package kattie

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

// trackSessionUsage updates session-level usage statistics
func (ut *UsageTracker) trackSessionUsage(ctx context.Context, usage TokenUsage) error {
	if ut.redisClient == nil {
		return nil // Skip if Redis not configured
	}

	key := ut.sessionUsageKey(usage.SessionID)

	// Get existing session usage or create new
	sessionUsage, err := ut.GetSessionUsage(ctx, usage.SessionID)
	if err != nil {
		// Create new session usage
		sessionUsage = &SessionUsage{
			SessionID:     usage.SessionID,
			ProviderUsage: make(map[string]*ProviderUsage),
			FirstRequest:  usage.Timestamp,
			LastRequest:   usage.Timestamp,
		}
	}

	// Update totals
	sessionUsage.TotalTokens += usage.TotalTokens
	sessionUsage.InputTokens += usage.InputTokens
	sessionUsage.OutputTokens += usage.OutputTokens
	sessionUsage.RequestCount++
	sessionUsage.TotalCost += usage.EstimatedCost
	sessionUsage.LastRequest = usage.Timestamp

	// Update provider usage
	providerKey := fmt.Sprintf("%s:%s", usage.Provider, usage.Model)
	if sessionUsage.ProviderUsage[providerKey] == nil {
		sessionUsage.ProviderUsage[providerKey] = &ProviderUsage{
			Provider: usage.Provider,
			Model:    usage.Model,
		}
	}

	providerUsage := sessionUsage.ProviderUsage[providerKey]
	providerUsage.TotalTokens += usage.TotalTokens
	providerUsage.InputTokens += usage.InputTokens
	providerUsage.OutputTokens += usage.OutputTokens
	providerUsage.RequestCount++
	providerUsage.TotalCost += usage.EstimatedCost
	providerUsage.LastUsed = usage.Timestamp

	// Update average response time
	if usage.ResponseTimeMs > 0 {
		if providerUsage.AvgResponseMs == 0 {
			providerUsage.AvgResponseMs = float64(usage.ResponseTimeMs)
		} else {
			// Running average: new_avg = (old_avg * (n-1) + new_value) / n
			providerUsage.AvgResponseMs = (providerUsage.AvgResponseMs*float64(providerUsage.RequestCount-1) + float64(usage.ResponseTimeMs)) / float64(providerUsage.RequestCount)
		}
	}

	// Add to request history (limited by config)
	if sessionUsage.RequestHistory == nil {
		sessionUsage.RequestHistory = make([]TokenUsage, 0)
	}
	sessionUsage.RequestHistory = append(sessionUsage.RequestHistory, usage)

	// Keep only the most recent requests
	if len(sessionUsage.RequestHistory) > ut.config.MaxRequestHistory {
		sessionUsage.RequestHistory = sessionUsage.RequestHistory[len(sessionUsage.RequestHistory)-ut.config.MaxRequestHistory:]
	}

	// Save to Redis
	data, err := json.Marshal(sessionUsage)
	if err != nil {
		return fmt.Errorf("failed to marshal session usage: %w", err)
	}

	if err := ut.redisClient.Set(ctx, key, data, ut.config.SessionTTL).Err(); err != nil {
		return fmt.Errorf("failed to save session usage: %w", err)
	}

	return nil
}

// trackPeriodUsage updates period-level usage statistics
func (ut *UsageTracker) trackPeriodUsage(ctx context.Context, usage TokenUsage) error {
	if ut.redisClient == nil {
		return nil
	}

	for _, periodType := range ut.config.EnabledPeriods {
		period := ut.formatPeriod(usage.Timestamp, periodType)
		key := ut.periodUsageKey(periodType, period)

		// Get existing period usage or create new
		periodUsage, err := ut.GetPeriodUsage(ctx, periodType, period)
		if err != nil {
			// Create new period usage
			periodUsage = &PeriodUsage{
				Period:        period,
				PeriodType:    periodType,
				ProviderUsage: make(map[string]*ProviderUsage),
				TopSessions:   make([]string, 0),
				CreatedAt:     usage.Timestamp,
				UpdatedAt:     usage.Timestamp,
			}
		}

		// Update totals
		periodUsage.TotalTokens += usage.TotalTokens
		periodUsage.InputTokens += usage.InputTokens
		periodUsage.OutputTokens += usage.OutputTokens
		periodUsage.RequestCount++
		periodUsage.TotalCost += usage.EstimatedCost
		periodUsage.UpdatedAt = usage.Timestamp

		// Track unique sessions
		sessionExists := false
		for _, sessionID := range periodUsage.TopSessions {
			if sessionID == usage.SessionID {
				sessionExists = true
				break
			}
		}
		if !sessionExists {
			periodUsage.TopSessions = append(periodUsage.TopSessions, usage.SessionID)
			periodUsage.SessionCount = len(periodUsage.TopSessions)
		}

		// Update provider usage for this period
		providerKey := fmt.Sprintf("%s:%s", usage.Provider, usage.Model)
		if periodUsage.ProviderUsage[providerKey] == nil {
			periodUsage.ProviderUsage[providerKey] = &ProviderUsage{
				Provider: usage.Provider,
				Model:    usage.Model,
			}
		}

		providerUsage := periodUsage.ProviderUsage[providerKey]
		providerUsage.TotalTokens += usage.TotalTokens
		providerUsage.InputTokens += usage.InputTokens
		providerUsage.OutputTokens += usage.OutputTokens
		providerUsage.RequestCount++
		providerUsage.TotalCost += usage.EstimatedCost
		providerUsage.LastUsed = usage.Timestamp

		// Update average response time
		if usage.ResponseTimeMs > 0 {
			if providerUsage.AvgResponseMs == 0 {
				providerUsage.AvgResponseMs = float64(usage.ResponseTimeMs)
			} else {
				providerUsage.AvgResponseMs = (providerUsage.AvgResponseMs*float64(providerUsage.RequestCount-1) + float64(usage.ResponseTimeMs)) / float64(providerUsage.RequestCount)
			}
		}

		// Save to Redis
		data, err := json.Marshal(periodUsage)
		if err != nil {
			return fmt.Errorf("failed to marshal period usage: %w", err)
		}

		if err := ut.redisClient.Set(ctx, key, data, ut.config.PeriodTTL).Err(); err != nil {
			return fmt.Errorf("failed to save period usage: %w", err)
		}
	}

	return nil
}

// checkCostAlerts checks if cost thresholds are exceeded
func (ut *UsageTracker) checkCostAlerts(ctx context.Context, usage TokenUsage) error {
	if ut.config.CostAlertThreshold == 0 {
		return nil
	}

	// Check daily cost alert
	today := ut.formatPeriod(time.Now(), PeriodTypeDaily)
	dailyUsage, err := ut.GetPeriodUsage(ctx, PeriodTypeDaily, today)
	if err != nil {
		return nil // Skip if can't get usage data
	}

	if dailyUsage.TotalCost >= ut.config.CostAlertThreshold {
		alertKey := ut.alertKey(fmt.Sprintf("daily_cost:%s", today))
		alertData := map[string]interface{}{
			"type":          "daily_cost_threshold",
			"period":        today,
			"total_cost":    dailyUsage.TotalCost,
			"threshold":     ut.config.CostAlertThreshold,
			"timestamp":     time.Now(),
			"total_tokens":  dailyUsage.TotalTokens,
			"request_count": dailyUsage.RequestCount,
		}

		data, _ := json.Marshal(alertData)
		ut.redisClient.Set(ctx, alertKey, data, 24*time.Hour)

		ut.logger.Warn("daily cost threshold exceeded",
			zap.Float64("total_cost", dailyUsage.TotalCost),
			zap.Float64("threshold", ut.config.CostAlertThreshold),
			zap.String("period", today))
	}

	return nil
}

// GetSessionUsage retrieves usage statistics for a specific session
func (ut *UsageTracker) GetSessionUsage(ctx context.Context, sessionID string) (*SessionUsage, error) {
	if ut.redisClient == nil {
		return nil, fmt.Errorf("redis client not configured")
	}

	key := ut.sessionUsageKey(sessionID)
	data, err := ut.redisClient.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("session usage not found")
		}
		return nil, fmt.Errorf("failed to get session usage: %w", err)
	}

	var usage SessionUsage
	if err := json.Unmarshal([]byte(data), &usage); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session usage: %w", err)
	}

	return &usage, nil
}

// GetPeriodUsage retrieves usage statistics for a specific period
func (ut *UsageTracker) GetPeriodUsage(ctx context.Context, periodType PeriodType, period string) (*PeriodUsage, error) {
	if ut.redisClient == nil {
		return nil, fmt.Errorf("redis client not configured")
	}

	key := ut.periodUsageKey(periodType, period)
	data, err := ut.redisClient.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("period usage not found")
		}
		return nil, fmt.Errorf("failed to get period usage: %w", err)
	}

	var usage PeriodUsage
	if err := json.Unmarshal([]byte(data), &usage); err != nil {
		return nil, fmt.Errorf("failed to unmarshal period usage: %w", err)
	}

	return &usage, nil
}

// GetUsageSummary returns a comprehensive usage summary
func (ut *UsageTracker) GetUsageSummary(ctx context.Context) (*UsageSummary, error) {
	summary := &UsageSummary{
		GeneratedAt: time.Now(),
	}

	// Get today's usage
	today := ut.formatPeriod(time.Now(), PeriodTypeDaily)
	if dailyUsage, err := ut.GetPeriodUsage(ctx, PeriodTypeDaily, today); err == nil {
		summary.Today = dailyUsage
	}

	// Get this week's usage
	thisWeek := ut.formatPeriod(time.Now(), PeriodTypeWeekly)
	if weeklyUsage, err := ut.GetPeriodUsage(ctx, PeriodTypeWeekly, thisWeek); err == nil {
		summary.ThisWeek = weeklyUsage
	}

	// Get this month's usage
	thisMonth := ut.formatPeriod(time.Now(), PeriodTypeMonthly)
	if monthlyUsage, err := ut.GetPeriodUsage(ctx, PeriodTypeMonthly, thisMonth); err == nil {
		summary.ThisMonth = monthlyUsage
	}

	// Get recent active sessions
	summary.RecentSessions = ut.getRecentActiveSessions(ctx, 10)

	// Get provider breakdown
	summary.ProviderBreakdown = ut.getProviderBreakdown(ctx)

	return summary, nil
}

// UsageSummary represents a comprehensive usage overview
type UsageSummary struct {
	GeneratedAt       time.Time                 `json:"generated_at"`
	Today             *PeriodUsage              `json:"today,omitempty"`
	ThisWeek          *PeriodUsage              `json:"this_week,omitempty"`
	ThisMonth         *PeriodUsage              `json:"this_month,omitempty"`
	RecentSessions    []string                  `json:"recent_sessions"`
	ProviderBreakdown map[string]*ProviderUsage `json:"provider_breakdown"`
	Alerts            []UsageAlert              `json:"alerts,omitempty"`
}

// UsageAlert represents a usage-related alert
type UsageAlert struct {
	Type      string                 `json:"type"`
	Level     string                 `json:"level"` // info, warning, critical
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// getRecentActiveSessions returns recently active session IDs
func (ut *UsageTracker) getRecentActiveSessions(ctx context.Context, limit int) []string {
	if ut.redisClient == nil {
		return []string{}
	}

	// Get all session usage keys
	pattern := ut.config.RedisPrefix + "session:*"
	keys, err := ut.redisClient.Keys(ctx, pattern).Result()
	if err != nil {
		ut.logger.Error("failed to get session keys", zap.Error(err))
		return []string{}
	}

	// Extract session IDs and sort by recency
	type sessionInfo struct {
		SessionID string
		LastUsed  time.Time
	}

	sessions := make([]sessionInfo, 0)
	for _, key := range keys {
		sessionID := strings.TrimPrefix(key, ut.config.RedisPrefix+"session:")
		if sessionUsage, err := ut.GetSessionUsage(ctx, sessionID); err == nil {
			sessions = append(sessions, sessionInfo{
				SessionID: sessionID,
				LastUsed:  sessionUsage.LastRequest,
			})
		}
	}

	// Sort by last used (most recent first)
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].LastUsed.After(sessions[j].LastUsed)
	})

	// Return up to limit session IDs
	result := make([]string, 0, limit)
	for i, session := range sessions {
		if i >= limit {
			break
		}
		result = append(result, session.SessionID)
	}

	return result
}

// getProviderBreakdown returns aggregated usage by providers
func (ut *UsageTracker) getProviderBreakdown(ctx context.Context) map[string]*ProviderUsage {
	breakdown := make(map[string]*ProviderUsage)

	// Get this month's usage for provider breakdown
	thisMonth := ut.formatPeriod(time.Now(), PeriodTypeMonthly)
	if monthlyUsage, err := ut.GetPeriodUsage(ctx, PeriodTypeMonthly, thisMonth); err == nil {
		for providerKey, usage := range monthlyUsage.ProviderUsage {
			breakdown[providerKey] = usage
		}
	}

	return breakdown
}

// ExportUsageData exports usage data in different formats
func (ut *UsageTracker) ExportUsageData(ctx context.Context, format string, periodType PeriodType, startDate, endDate time.Time) ([]byte, error) {
	// Get usage data for the specified period
	var allData []interface{}

	current := startDate
	for current.Before(endDate) || current.Equal(endDate) {
		period := ut.formatPeriod(current, periodType)
		if usage, err := ut.GetPeriodUsage(ctx, periodType, period); err == nil {
			allData = append(allData, usage)
		}

		// Move to next period
		switch periodType {
		case PeriodTypeDaily:
			current = current.AddDate(0, 0, 1)
		case PeriodTypeWeekly:
			current = current.AddDate(0, 0, 7)
		case PeriodTypeMonthly:
			current = current.AddDate(0, 1, 0)
		}
	}

	switch strings.ToLower(format) {
	case "json":
		return json.MarshalIndent(allData, "", "  ")
	case "csv":
		return ut.exportToCSV(allData)
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

// exportToCSV converts usage data to CSV format
func (ut *UsageTracker) exportToCSV(data []interface{}) ([]byte, error) {
	if len(data) == 0 {
		return []byte("No data available"), nil
	}

	// CSV headers
	csv := "Period,Period Type,Total Tokens,Input Tokens,Output Tokens,Request Count,Session Count,Total Cost,Updated At\n"

	// CSV data rows
	for _, item := range data {
		if usage, ok := item.(*PeriodUsage); ok {
			csv += fmt.Sprintf("%s,%s,%d,%d,%d,%d,%d,%.4f,%s\n",
				usage.Period,
				usage.PeriodType,
				usage.TotalTokens,
				usage.InputTokens,
				usage.OutputTokens,
				usage.RequestCount,
				usage.SessionCount,
				usage.TotalCost,
				usage.UpdatedAt.Format(time.RFC3339))
		}
	}

	return []byte(csv), nil
}

// UpdateCostRates updates cost rates for providers
func (ut *UsageTracker) UpdateCostRates(rates map[string]CostRate) {
	for key, rate := range rates {
		rate.LastUpdated = time.Now()
		ut.costRates[key] = rate
	}
	ut.logger.Info("cost rates updated", zap.Int("count", len(rates)))
}

// GetCostRates returns current cost rates
func (ut *UsageTracker) GetCostRates() map[string]CostRate {
	result := make(map[string]CostRate)
	for key, rate := range ut.costRates {
		result[key] = rate
	}
	return result
}
