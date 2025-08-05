package kattie

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// DebugConfig holds debug system configuration
type DebugConfig struct {
	Enabled       bool   `json:"enabled" yaml:"enabled"`
	WebPort       int    `json:"web_port" yaml:"web_port"`
	WebHost       string `json:"web_host" yaml:"web_host"`
	EnableWebUI   bool   `json:"enable_web_ui" yaml:"enable_web_ui"`
	EnableTracing bool   `json:"enable_tracing" yaml:"enable_tracing"`

	// Data retention settings
	MaxTraceEvents int           `json:"max_trace_events" yaml:"max_trace_events"`
	TraceRetention time.Duration `json:"trace_retention" yaml:"trace_retention"`
	RedisPrefix    string        `json:"redis_prefix" yaml:"redis_prefix"`

	// Security settings
	EnableAuth bool     `json:"enable_auth" yaml:"enable_auth"`
	AllowedIPs []string `json:"allowed_ips" yaml:"allowed_ips"`
	AuthToken  string   `json:"auth_token" yaml:"auth_token"`

	// Performance settings
	MaxConcurrentConns int  `json:"max_concurrent_connections" yaml:"max_concurrent_connections"`
	EnableCompression  bool `json:"enable_compression" yaml:"enable_compression"`
}

// DefaultDebugConfig returns default debug configuration
func DefaultDebugConfig() DebugConfig {
	return DebugConfig{
		Enabled:            false, // Disabled by default for production safety
		WebPort:            8080,
		WebHost:            "localhost",
		EnableWebUI:        true,
		EnableTracing:      true,
		MaxTraceEvents:     1000,
		TraceRetention:     24 * time.Hour,
		RedisPrefix:        "kattie:debug:",
		EnableAuth:         false,
		AllowedIPs:         []string{"127.0.0.1", "::1"},
		MaxConcurrentConns: 100,
		EnableCompression:  true,
	}
}

// DebugManager manages debug system and web interface
type DebugManager struct {
	config         DebugConfig
	logger         *zap.Logger
	redisClient    *redis.Client
	kattieInstance *Kattie

	// Web server components
	server    *http.Server
	upgrader  websocket.Upgrader
	clients   map[*websocket.Conn]bool
	clientsMu sync.RWMutex

	// Debug data storage
	traceEvents   []DebugEvent
	traceEventsMu sync.RWMutex

	// Real-time metrics
	metrics   *DebugMetrics
	metricsMu sync.RWMutex

	// Event channels
	eventChan   chan DebugEvent
	metricsChan chan MetricUpdate

	// Lifecycle management
	running   bool
	runningMu sync.RWMutex
}

// DebugEvent represents a debug event in the system
type DebugEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"` // chat, intent, middleware, security, provider
	Category  string                 `json:"category"`
	Timestamp time.Time              `json:"timestamp"`
	SessionID string                 `json:"session_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Duration  time.Duration          `json:"duration,omitempty"`
	Success   bool                   `json:"success"`
	Error     string                 `json:"error,omitempty"`
	Tags      []string               `json:"tags,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// DebugMetrics holds real-time metrics for debug dashboard
type DebugMetrics struct {
	StartTime       time.Time `json:"start_time"`
	TotalRequests   int64     `json:"total_requests"`
	ActiveSessions  int       `json:"active_sessions"`
	TotalIntents    int64     `json:"total_intents"`
	SuccessfulChats int64     `json:"successful_chats"`
	FailedChats     int64     `json:"failed_chats"`

	// Token metrics
	TokensUsed int64   `json:"tokens_used"`
	TokenCost  float64 `json:"token_cost"`

	// Performance metrics
	AvgResponseTime time.Duration `json:"avg_response_time"`
	P95ResponseTime time.Duration `json:"p95_response_time"`

	// Provider metrics
	ProviderStats map[string]ProviderMetric `json:"provider_stats"`

	// Security metrics
	SecurityEvents   int64 `json:"security_events"`
	BlockedRequests  int64 `json:"blocked_requests"`
	ThreatDetections int64 `json:"threat_detections"`

	// System health
	MemoryUsage      int64 `json:"memory_usage"`
	GoRoutines       int   `json:"goroutines"`
	RedisConnections int   `json:"redis_connections"`

	LastUpdated time.Time `json:"last_updated"`
}

// ProviderMetric holds metrics for a specific provider
type ProviderMetric struct {
	Name            string        `json:"name"`
	RequestCount    int64         `json:"request_count"`
	SuccessCount    int64         `json:"success_count"`
	ErrorCount      int64         `json:"error_count"`
	AvgResponseTime time.Duration `json:"avg_response_time"`
	TokensUsed      int64         `json:"tokens_used"`
	Cost            float64       `json:"cost"`
	LastUsed        time.Time     `json:"last_used"`
}

// MetricUpdate represents a real-time metric update
type MetricUpdate struct {
	Type      string                 `json:"type"`
	Field     string                 `json:"field"`
	Value     interface{}            `json:"value"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// ChatTraceData represents chat flow trace information
type ChatTraceData struct {
	SessionID     string                 `json:"session_id"`
	UserID        string                 `json:"user_id"`
	UserMessage   string                 `json:"user_message"`
	LLMResponse   string                 `json:"llm_response"`
	Provider      string                 `json:"provider"`
	Model         string                 `json:"model"`
	TokensUsed    int                    `json:"tokens_used"`
	Duration      time.Duration          `json:"duration"`
	IntentsCalled []IntentTraceData      `json:"intents_called,omitempty"`
	Middleware    []MiddlewareTraceData  `json:"middleware,omitempty"`
	Security      *SecurityTraceData     `json:"security,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// IntentTraceData represents intent execution trace
type IntentTraceData struct {
	Code       string                 `json:"code"`
	Parameters map[string]interface{} `json:"parameters"`
	Response   interface{}            `json:"response"`
	Duration   time.Duration          `json:"duration"`
	Success    bool                   `json:"success"`
	Error      string                 `json:"error,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// MiddlewareTraceData represents middleware execution trace
type MiddlewareTraceData struct {
	Name     string                 `json:"name"`
	Priority int                    `json:"priority"`
	Duration time.Duration          `json:"duration"`
	Success  bool                   `json:"success"`
	Error    string                 `json:"error,omitempty"`
	Warnings []string               `json:"warnings,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// SecurityTraceData represents security processing trace
type SecurityTraceData struct {
	IPAddress        string        `json:"ip_address"`
	SpamScore        float64       `json:"spam_score"`
	ThreatScore      float64       `json:"threat_score"`
	ReputationScore  float64       `json:"reputation_score"`
	BlockedRequest   bool          `json:"blocked_request"`
	DetectedPatterns []string      `json:"detected_patterns,omitempty"`
	SecurityEvents   []string      `json:"security_events,omitempty"`
	Duration         time.Duration `json:"duration"`
}

// NewDebugManager creates a new debug manager
func NewDebugManager(config DebugConfig, logger *zap.Logger, redisClient *redis.Client, kattieInstance *Kattie) *DebugManager {
	if config.RedisPrefix == "" {
		config.RedisPrefix = "kattie:debug:"
	}

	dm := &DebugManager{
		config:         config,
		logger:         logger,
		redisClient:    redisClient,
		kattieInstance: kattieInstance,
		clients:        make(map[*websocket.Conn]bool),
		traceEvents:    make([]DebugEvent, 0, config.MaxTraceEvents),
		metrics: &DebugMetrics{
			StartTime:     time.Now(),
			ProviderStats: make(map[string]ProviderMetric),
			LastUpdated:   time.Now(),
		},
		eventChan:   make(chan DebugEvent, 1000),
		metricsChan: make(chan MetricUpdate, 1000),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				// In production, implement proper origin checking
				return true
			},
		},
	}

	return dm
}

// Start starts the debug system and web server
func (dm *DebugManager) Start() error {
	if !dm.config.Enabled {
		dm.logger.Info("debug system disabled")
		return nil
	}

	dm.runningMu.Lock()
	if dm.running {
		dm.runningMu.Unlock()
		return fmt.Errorf("debug system already running")
	}
	dm.running = true
	dm.runningMu.Unlock()

	// Start event processor
	go dm.processEvents()

	// Start metrics updater
	go dm.updateMetrics()

	// Start web server if enabled
	if dm.config.EnableWebUI {
		if err := dm.startWebServer(); err != nil {
			dm.running = false
			return fmt.Errorf("failed to start debug web server: %w", err)
		}
	}

	dm.logger.Info("debug system started",
		zap.String("host", dm.config.WebHost),
		zap.Int("port", dm.config.WebPort),
		zap.Bool("web_ui", dm.config.EnableWebUI),
		zap.Bool("tracing", dm.config.EnableTracing))

	return nil
}

// Stop stops the debug system
func (dm *DebugManager) Stop() error {
	dm.runningMu.Lock()
	if !dm.running {
		dm.runningMu.Unlock()
		return nil
	}
	dm.running = false
	dm.runningMu.Unlock()

	// Close all WebSocket connections
	dm.clientsMu.Lock()
	for client := range dm.clients {
		client.Close()
	}
	dm.clients = make(map[*websocket.Conn]bool)
	dm.clientsMu.Unlock()

	// Stop web server
	if dm.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := dm.server.Shutdown(ctx); err != nil {
			dm.logger.Error("error shutting down debug server", zap.Error(err))
		}
	}

	// Close channels
	close(dm.eventChan)
	close(dm.metricsChan)

	dm.logger.Info("debug system stopped")
	return nil
}

// IsRunning returns whether debug system is running
func (dm *DebugManager) IsRunning() bool {
	dm.runningMu.RLock()
	defer dm.runningMu.RUnlock()
	return dm.running
}

// LogEvent logs a debug event
func (dm *DebugManager) LogEvent(event DebugEvent) {
	if !dm.config.Enabled || !dm.config.EnableTracing {
		return
	}

	event.ID = fmt.Sprintf("evt_%d", time.Now().UnixNano())
	event.Timestamp = time.Now()

	select {
	case dm.eventChan <- event:
		// Event queued successfully
	default:
		// Channel full, drop event
		dm.logger.Warn("debug event channel full, dropping event")
	}
}

// LogChatTrace logs a complete chat trace
func (dm *DebugManager) LogChatTrace(trace ChatTraceData) {
	event := DebugEvent{
		Type:      "chat",
		Category:  "trace",
		SessionID: trace.SessionID,
		UserID:    trace.UserID,
		Message:   fmt.Sprintf("Chat completed: %s", trace.Provider),
		Duration:  trace.Duration,
		Success:   true,
		Data: map[string]interface{}{
			"trace": trace,
		},
		Tags: []string{"chat", "trace", trace.Provider},
	}

	dm.LogEvent(event)
}

// LogIntentExecution logs intent execution
func (dm *DebugManager) LogIntentExecution(sessionID, userID, intentCode string, duration time.Duration, success bool, err error) {
	event := DebugEvent{
		Type:      "intent",
		Category:  "execution",
		SessionID: sessionID,
		UserID:    userID,
		Message:   fmt.Sprintf("Intent executed: %s", intentCode),
		Duration:  duration,
		Success:   success,
		Tags:      []string{"intent", intentCode},
		Data: map[string]interface{}{
			"intent_code": intentCode,
		},
	}

	if err != nil {
		event.Error = err.Error()
	}

	dm.LogEvent(event)
}

// LogMiddlewareExecution logs middleware execution
func (dm *DebugManager) LogMiddlewareExecution(sessionID, userID, middlewareName string, duration time.Duration, success bool, err error) {
	event := DebugEvent{
		Type:      "middleware",
		Category:  "execution",
		SessionID: sessionID,
		UserID:    userID,
		Message:   fmt.Sprintf("Middleware executed: %s", middlewareName),
		Duration:  duration,
		Success:   success,
		Tags:      []string{"middleware", middlewareName},
		Data: map[string]interface{}{
			"middleware_name": middlewareName,
		},
	}

	if err != nil {
		event.Error = err.Error()
	}

	dm.LogEvent(event)
}

// LogSecurityEvent logs security-related events
func (dm *DebugManager) LogSecurityEvent(eventType, clientIP, userID string, blocked bool, details map[string]interface{}) {
	event := DebugEvent{
		Type:     "security",
		Category: eventType,
		UserID:   userID,
		Message:  fmt.Sprintf("Security event: %s from %s", eventType, clientIP),
		Success:  !blocked,
		Tags:     []string{"security", eventType},
		Data: map[string]interface{}{
			"client_ip": clientIP,
			"blocked":   blocked,
			"details":   details,
		},
	}

	dm.LogEvent(event)
}

// LogProviderCall logs LLM provider calls
func (dm *DebugManager) LogProviderCall(provider, model string, duration time.Duration, tokensUsed int, success bool, err error) {
	event := DebugEvent{
		Type:     "provider",
		Category: "call",
		Message:  fmt.Sprintf("Provider call: %s/%s", provider, model),
		Duration: duration,
		Success:  success,
		Tags:     []string{"provider", provider, model},
		Data: map[string]interface{}{
			"provider":    provider,
			"model":       model,
			"tokens_used": tokensUsed,
		},
	}

	if err != nil {
		event.Error = err.Error()
	}

	dm.LogEvent(event)
}

// GetMetrics returns current debug metrics
func (dm *DebugManager) GetMetrics() DebugMetrics {
	dm.metricsMu.RLock()
	defer dm.metricsMu.RUnlock()

	// Create a copy to avoid race conditions
	metrics := *dm.metrics
	return metrics
}

// GetRecentEvents returns recent debug events
func (dm *DebugManager) GetRecentEvents(limit int) []DebugEvent {
	dm.traceEventsMu.RLock()
	defer dm.traceEventsMu.RUnlock()

	if limit <= 0 || limit > len(dm.traceEvents) {
		limit = len(dm.traceEvents)
	}

	events := make([]DebugEvent, limit)
	copy(events, dm.traceEvents[len(dm.traceEvents)-limit:])

	return events
}

// GetConfig returns current debug configuration
func (dm *DebugManager) GetConfig() DebugConfig {
	return dm.config
}

// processEvents processes debug events in background
func (dm *DebugManager) processEvents() {
	defer func() {
		if r := recover(); r != nil {
			dm.logger.Error("panic in debug event processor", zap.Any("panic", r))
		}
	}()

	for event := range dm.eventChan {
		// Store event
		dm.storeEvent(event)

		// Broadcast to WebSocket clients
		dm.broadcastEvent(event)

		// Update metrics based on event
		dm.updateMetricsFromEvent(event)
	}
}

// storeEvent stores debug event
func (dm *DebugManager) storeEvent(event DebugEvent) {
	dm.traceEventsMu.Lock()
	defer dm.traceEventsMu.Unlock()

	// Add to in-memory storage
	dm.traceEvents = append(dm.traceEvents, event)

	// Trim if exceeds max
	if len(dm.traceEvents) > dm.config.MaxTraceEvents {
		dm.traceEvents = dm.traceEvents[len(dm.traceEvents)-dm.config.MaxTraceEvents:]
	}

	// Store in Redis for persistence (optional)
	if dm.redisClient != nil {
		go dm.storeEventInRedis(event)
	}
}

// storeEventInRedis stores event in Redis
func (dm *DebugManager) storeEventInRedis(event DebugEvent) {
	defer func() {
		if r := recover(); r != nil {
			dm.logger.Error("panic storing debug event in Redis", zap.Any("panic", r))
		}
	}()

	key := dm.config.RedisPrefix + "events:" + event.ID
	data, err := json.Marshal(event)
	if err != nil {
		dm.logger.Error("failed to marshal debug event", zap.Error(err))
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := dm.redisClient.Set(ctx, key, data, dm.config.TraceRetention).Err(); err != nil {
		dm.logger.Error("failed to store debug event in Redis", zap.Error(err))
	}
}

// broadcastEvent broadcasts event to WebSocket clients
func (dm *DebugManager) broadcastEvent(event DebugEvent) {
	dm.clientsMu.RLock()
	clients := make([]*websocket.Conn, 0, len(dm.clients))
	for client := range dm.clients {
		clients = append(clients, client)
	}
	dm.clientsMu.RUnlock()

	if len(clients) == 0 {
		return
	}

	message, err := json.Marshal(map[string]interface{}{
		"type": "event",
		"data": event,
	})
	if err != nil {
		return
	}

	// Broadcast to all clients
	for _, client := range clients {
		go func(conn *websocket.Conn) {
			defer func() {
				if r := recover(); r != nil {
					dm.logger.Error("panic broadcasting to WebSocket client", zap.Any("panic", r))
				}
			}()

			if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
				// Remove disconnected client
				dm.clientsMu.Lock()
				delete(dm.clients, conn)
				dm.clientsMu.Unlock()
				conn.Close()
			}
		}(client)
	}
}

// updateMetrics updates debug metrics periodically
func (dm *DebugManager) updateMetrics() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			dm.collectSystemMetrics()
		case update := <-dm.metricsChan:
			dm.applyMetricUpdate(update)
		}

		dm.runningMu.RLock()
		running := dm.running
		dm.runningMu.RUnlock()

		if !running {
			break
		}
	}
}

// collectSystemMetrics collects system-wide metrics
func (dm *DebugManager) collectSystemMetrics() {
	dm.metricsMu.Lock()
	defer dm.metricsMu.Unlock()

	dm.metrics.LastUpdated = time.Now()

	// Update active sessions count if session manager available
	if dm.kattieInstance != nil {
		// This would integrate with actual session manager
		// dm.metrics.ActiveSessions = dm.kattieInstance.GetActiveSessionsCount()
	}

	// Broadcast metrics update to WebSocket clients
	go dm.broadcastMetrics()
}

// broadcastMetrics broadcasts metrics to WebSocket clients
func (dm *DebugManager) broadcastMetrics() {
	metrics := dm.GetMetrics()

	message, err := json.Marshal(map[string]interface{}{
		"type": "metrics",
		"data": metrics,
	})
	if err != nil {
		return
	}

	dm.clientsMu.RLock()
	clients := make([]*websocket.Conn, 0, len(dm.clients))
	for client := range dm.clients {
		clients = append(clients, client)
	}
	dm.clientsMu.RUnlock()

	for _, client := range clients {
		go func(conn *websocket.Conn) {
			defer func() {
				if r := recover(); r != nil {
					dm.logger.Error("panic broadcasting metrics to WebSocket client", zap.Any("panic", r))
				}
			}()

			if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
				dm.clientsMu.Lock()
				delete(dm.clients, conn)
				dm.clientsMu.Unlock()
				conn.Close()
			}
		}(client)
	}
}

// updateMetricsFromEvent updates metrics based on debug events
func (dm *DebugManager) updateMetricsFromEvent(event DebugEvent) {
	dm.metricsMu.Lock()
	defer dm.metricsMu.Unlock()

	switch event.Type {
	case "chat":
		dm.metrics.TotalRequests++
		if event.Success {
			dm.metrics.SuccessfulChats++
		} else {
			dm.metrics.FailedChats++
		}

		// Update response time metrics
		if event.Duration > 0 {
			// Simplified response time calculation
			if dm.metrics.AvgResponseTime == 0 {
				dm.metrics.AvgResponseTime = event.Duration
			} else {
				dm.metrics.AvgResponseTime = (dm.metrics.AvgResponseTime + event.Duration) / 2
			}
		}

	case "intent":
		dm.metrics.TotalIntents++

	case "security":
		dm.metrics.SecurityEvents++
		if !event.Success {
			dm.metrics.BlockedRequests++
		}
		if event.Category == "threat" {
			dm.metrics.ThreatDetections++
		}

	case "provider":
		if providerName, ok := event.Data["provider"].(string); ok {
			metric := dm.metrics.ProviderStats[providerName]
			metric.Name = providerName
			metric.RequestCount++
			if event.Success {
				metric.SuccessCount++
			} else {
				metric.ErrorCount++
			}
			metric.LastUsed = event.Timestamp

			if event.Duration > 0 {
				if metric.AvgResponseTime == 0 {
					metric.AvgResponseTime = event.Duration
				} else {
					metric.AvgResponseTime = (metric.AvgResponseTime + event.Duration) / 2
				}
			}

			if tokens, ok := event.Data["tokens_used"].(int); ok {
				metric.TokensUsed += int64(tokens)
				dm.metrics.TokensUsed += int64(tokens)
			}

			dm.metrics.ProviderStats[providerName] = metric
		}
	}
}

// applyMetricUpdate applies a metric update
func (dm *DebugManager) applyMetricUpdate(update MetricUpdate) {
	dm.metricsMu.Lock()
	defer dm.metricsMu.Unlock()

	// Apply the metric update based on type and field
	// This would be implemented based on specific metric update needs
	dm.metrics.LastUpdated = time.Now()
}
