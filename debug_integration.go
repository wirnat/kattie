package kattie

import (
	"runtime"
	"time"
)

// IntegrateDebugWithSystems integrates debug logging with all existing systems
func (k *Kattie) IntegrateDebugWithSystems() {
	if k.debugManager == nil {
		return
	}

	k.logger.Info("integrating debug system with existing components")

	// Start periodic system metrics collection
	go k.collectSystemMetrics()
}

// collectSystemMetrics collects system-wide metrics periodically
func (k *Kattie) collectSystemMetrics() {
	if k.debugManager == nil {
		return
	}

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// Check if debug system is still running
		if !k.debugManager.IsRunning() {
			break
		}

		// Collect memory and runtime metrics
		var m runtime.MemStats
		runtime.ReadMemStats(&m)

		// Update debug metrics
		update := MetricUpdate{
			Type:      "system",
			Field:     "memory_usage",
			Value:     m.Alloc,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"total_alloc": m.TotalAlloc,
				"sys":         m.Sys,
				"gc_cycles":   m.NumGC,
				"goroutines":  runtime.NumGoroutine(),
			},
		}

		select {
		case k.debugManager.metricsChan <- update:
		default:
			// Channel full, skip this update
		}
	}
}

// logChatEvent logs chat-related debug events
func (k *Kattie) logChatEvent(sessionID, userID, provider, model string, duration time.Duration, tokensUsed int, success bool, err error) {
	if k.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:      "chat",
		Category:  "execution",
		SessionID: sessionID,
		UserID:    userID,
		Message:   "Chat request processed",
		Duration:  duration,
		Success:   success,
		Data: map[string]interface{}{
			"provider":    provider,
			"model":       model,
			"tokens_used": tokensUsed,
		},
		Tags: []string{"chat", provider, model},
	}

	if err != nil {
		event.Error = err.Error()
	}

	k.debugManager.LogEvent(event)
}

// logIntentEvent logs intent execution debug events
func (k *Kattie) logIntentEvent(sessionID, userID, intentCode string, parameters map[string]interface{}, duration time.Duration, success bool, err error) {
	if k.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:      "intent",
		Category:  "execution",
		SessionID: sessionID,
		UserID:    userID,
		Message:   "Intent executed: " + intentCode,
		Duration:  duration,
		Success:   success,
		Data: map[string]interface{}{
			"intent_code": intentCode,
			"parameters":  parameters,
		},
		Tags: []string{"intent", intentCode},
	}

	if err != nil {
		event.Error = err.Error()
	}

	k.debugManager.LogEvent(event)
}

// logMiddlewareEvent logs middleware execution debug events
func (k *Kattie) logMiddlewareEvent(sessionID, userID, middlewareName string, priority int, duration time.Duration, success bool, warnings []string, err error) {
	if k.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:      "middleware",
		Category:  "execution",
		SessionID: sessionID,
		UserID:    userID,
		Message:   "Middleware executed: " + middlewareName,
		Duration:  duration,
		Success:   success,
		Data: map[string]interface{}{
			"middleware_name": middlewareName,
			"priority":        priority,
			"warnings":        warnings,
		},
		Tags: []string{"middleware", middlewareName},
	}

	if err != nil {
		event.Error = err.Error()
	}

	k.debugManager.LogEvent(event)
}

// logSecurityEvent logs security-related debug events
func (k *Kattie) logSecurityEvent(eventType, clientIP, userID, sessionID string, blocked bool, spamScore, threatScore float64, details map[string]interface{}) {
	if k.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:      "security",
		Category:  eventType,
		SessionID: sessionID,
		UserID:    userID,
		Message:   "Security event: " + eventType,
		Success:   !blocked,
		Data: map[string]interface{}{
			"client_ip":    clientIP,
			"blocked":      blocked,
			"spam_score":   spamScore,
			"threat_score": threatScore,
			"details":      details,
		},
		Tags: []string{"security", eventType},
	}

	k.debugManager.LogEvent(event)
}

// logProviderEvent logs LLM provider call debug events
func (k *Kattie) logProviderEvent(provider, model string, duration time.Duration, tokensUsed int, cost float64, success bool, err error) {
	if k.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:     "provider",
		Category: "call",
		Message:  "Provider API call: " + provider + "/" + model,
		Duration: duration,
		Success:  success,
		Data: map[string]interface{}{
			"provider":    provider,
			"model":       model,
			"tokens_used": tokensUsed,
			"cost":        cost,
		},
		Tags: []string{"provider", provider, model},
	}

	if err != nil {
		event.Error = err.Error()
	}

	k.debugManager.LogEvent(event)
}

// logUsageEvent logs usage tracking debug events
func (k *Kattie) logUsageEvent(sessionID, userID, provider string, tokensUsed int, cost float64, period string) {
	if k.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:      "usage",
		Category:  "tracking",
		SessionID: sessionID,
		UserID:    userID,
		Message:   "Token usage tracked",
		Success:   true,
		Data: map[string]interface{}{
			"provider":    provider,
			"tokens_used": tokensUsed,
			"cost":        cost,
			"period":      period,
		},
		Tags: []string{"usage", provider, period},
	}

	k.debugManager.LogEvent(event)
}

// LogChatWithDebug logs a simulated chat interaction for debug purposes
func (k *Kattie) LogChatWithDebug(sessionID, userID, message, response string, provider, model string, tokensUsed int, duration time.Duration, success bool, err error) {
	if k.debugManager == nil {
		return
	}

	// Log chat start event
	k.debugManager.LogEvent(DebugEvent{
		Type:      "chat",
		Category:  "start",
		SessionID: sessionID,
		UserID:    userID,
		Message:   "Chat request started",
		Success:   true,
		Data: map[string]interface{}{
			"user_message": message,
		},
		Tags: []string{"chat", "start"},
	})

	// Create detailed chat trace
	trace := ChatTraceData{
		SessionID:     sessionID,
		UserID:        userID,
		UserMessage:   message,
		LLMResponse:   response,
		Provider:      provider,
		Model:         model,
		TokensUsed:    tokensUsed,
		Duration:      duration,
		IntentsCalled: []IntentTraceData{},     // Would be populated by intent system
		Middleware:    []MiddlewareTraceData{}, // Would be populated by middleware system
		Security:      nil,                     // Would be populated by security system
	}

	k.debugManager.LogChatTrace(trace)
	k.logChatEvent(sessionID, userID, provider, model, duration, tokensUsed, success, err)
}

// CreateDebugTrace creates a comprehensive debug trace for a request
func (k *Kattie) CreateDebugTrace(sessionID, userID string) *DebugTrace {
	if k.debugManager == nil {
		return nil
	}

	return &DebugTrace{
		SessionID:       sessionID,
		UserID:          userID,
		StartTime:       time.Now(),
		debugManager:    k.debugManager,
		Events:          make([]DebugEvent, 0),
		IntentCalls:     make([]IntentTraceData, 0),
		MiddlewareSteps: make([]MiddlewareTraceData, 0),
	}
}

// DebugTrace represents a complete debug trace for a request
type DebugTrace struct {
	SessionID       string                `json:"session_id"`
	UserID          string                `json:"user_id"`
	StartTime       time.Time             `json:"start_time"`
	EndTime         time.Time             `json:"end_time"`
	Duration        time.Duration         `json:"duration"`
	Events          []DebugEvent          `json:"events"`
	IntentCalls     []IntentTraceData     `json:"intent_calls"`
	MiddlewareSteps []MiddlewareTraceData `json:"middleware_steps"`
	SecurityChecks  *SecurityTraceData    `json:"security_checks,omitempty"`

	// Internal
	debugManager *DebugManager
}

// AddEvent adds an event to the debug trace
func (dt *DebugTrace) AddEvent(eventType, category, message string, data map[string]interface{}) {
	if dt.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:      eventType,
		Category:  category,
		SessionID: dt.SessionID,
		UserID:    dt.UserID,
		Message:   message,
		Success:   true,
		Data:      data,
		Tags:      []string{eventType, category},
	}

	dt.Events = append(dt.Events, event)
	dt.debugManager.LogEvent(event)
}

// AddIntentCall adds an intent call to the debug trace
func (dt *DebugTrace) AddIntentCall(intentCode string, parameters map[string]interface{}, response interface{}, duration time.Duration, success bool, err error) {
	intentTrace := IntentTraceData{
		Code:       intentCode,
		Parameters: parameters,
		Response:   response,
		Duration:   duration,
		Success:    success,
	}

	if err != nil {
		intentTrace.Error = err.Error()
	}

	dt.IntentCalls = append(dt.IntentCalls, intentTrace)

	// Also log as debug event
	dt.AddEvent("intent", "execution", "Intent executed: "+intentCode, map[string]interface{}{
		"intent_code": intentCode,
		"parameters":  parameters,
		"success":     success,
		"duration_ms": duration.Milliseconds(),
	})
}

// AddMiddlewareStep adds a middleware step to the debug trace
func (dt *DebugTrace) AddMiddlewareStep(name string, priority int, duration time.Duration, success bool, warnings []string, err error) {
	middlewareTrace := MiddlewareTraceData{
		Name:     name,
		Priority: priority,
		Duration: duration,
		Success:  success,
		Warnings: warnings,
	}

	if err != nil {
		middlewareTrace.Error = err.Error()
	}

	dt.MiddlewareSteps = append(dt.MiddlewareSteps, middlewareTrace)

	// Also log as debug event
	dt.AddEvent("middleware", "execution", "Middleware executed: "+name, map[string]interface{}{
		"middleware_name": name,
		"priority":        priority,
		"success":         success,
		"duration_ms":     duration.Milliseconds(),
		"warnings":        warnings,
	})
}

// AddSecurityCheck adds security check results to the debug trace
func (dt *DebugTrace) AddSecurityCheck(clientIP string, spamScore, threatScore, reputationScore float64, blocked bool, detectedPatterns, securityEvents []string, duration time.Duration) {
	dt.SecurityChecks = &SecurityTraceData{
		IPAddress:        clientIP,
		SpamScore:        spamScore,
		ThreatScore:      threatScore,
		ReputationScore:  reputationScore,
		BlockedRequest:   blocked,
		DetectedPatterns: detectedPatterns,
		SecurityEvents:   securityEvents,
		Duration:         duration,
	}

	// Also log as debug event
	dt.AddEvent("security", "check", "Security check completed", map[string]interface{}{
		"client_ip":        clientIP,
		"spam_score":       spamScore,
		"threat_score":     threatScore,
		"reputation_score": reputationScore,
		"blocked":          blocked,
		"patterns":         detectedPatterns,
		"duration_ms":      duration.Milliseconds(),
	})
}

// Complete completes the debug trace
func (dt *DebugTrace) Complete() {
	dt.EndTime = time.Now()
	dt.Duration = dt.EndTime.Sub(dt.StartTime)

	// Log completion event
	dt.AddEvent("trace", "complete", "Debug trace completed", map[string]interface{}{
		"total_duration_ms": dt.Duration.Milliseconds(),
		"events_count":      len(dt.Events),
		"intents_count":     len(dt.IntentCalls),
		"middleware_count":  len(dt.MiddlewareSteps),
		"security_enabled":  dt.SecurityChecks != nil,
	})
}

// GetTraceData returns the complete trace data
func (dt *DebugTrace) GetTraceData() ChatTraceData {
	return ChatTraceData{
		SessionID:     dt.SessionID,
		UserID:        dt.UserID,
		Duration:      dt.Duration,
		IntentsCalled: dt.IntentCalls,
		Middleware:    dt.MiddlewareSteps,
		Security:      dt.SecurityChecks,
		Metadata: map[string]interface{}{
			"start_time":   dt.StartTime,
			"end_time":     dt.EndTime,
			"events_count": len(dt.Events),
		},
	}
}
