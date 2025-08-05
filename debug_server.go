package kattie

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// startWebServer starts the debug web server
func (dm *DebugManager) startWebServer() error {
	mux := http.NewServeMux()

	// Static files and web UI
	mux.HandleFunc("/", dm.handleHome)
	mux.HandleFunc("/api/metrics", dm.handleMetrics)
	mux.HandleFunc("/api/events", dm.handleEvents)
	mux.HandleFunc("/api/config", dm.handleConfig)
	mux.HandleFunc("/api/sessions", dm.handleSessions)
	mux.HandleFunc("/api/providers", dm.handleProviders)
	mux.HandleFunc("/api/security", dm.handleSecurity)
	mux.HandleFunc("/api/health", dm.handleHealth)
	mux.HandleFunc("/ws", dm.handleWebSocket)

	// Static assets
	mux.HandleFunc("/static/", dm.handleStatic)

	address := fmt.Sprintf("%s:%d", dm.config.WebHost, dm.config.WebPort)
	dm.server = &http.Server{
		Addr:    address,
		Handler: dm.securityMiddleware(mux),
	}

	go func() {
		dm.logger.Info("debug web server starting", zap.String("address", address))
		if err := dm.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			dm.logger.Error("debug web server error", zap.Error(err))
		}
	}()

	return nil
}

// securityMiddleware applies security checks to HTTP requests
func (dm *DebugManager) securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// IP filtering
		if len(dm.config.AllowedIPs) > 0 {
			clientIP := dm.getClientIP(r)
			allowed := false
			for _, allowedIP := range dm.config.AllowedIPs {
				if clientIP == allowedIP || strings.HasPrefix(clientIP, allowedIP) {
					allowed = true
					break
				}
			}
			if !allowed {
				http.Error(w, "Access denied", http.StatusForbidden)
				return
			}
		}

		// Token authentication
		if dm.config.EnableAuth && dm.config.AuthToken != "" {
			token := r.Header.Get("Authorization")
			if token != "Bearer "+dm.config.AuthToken {
				// Also check query parameter
				queryToken := r.URL.Query().Get("token")
				if queryToken != dm.config.AuthToken {
					http.Error(w, "Unauthorized", http.StatusUnauthorized)
					return
				}
			}
		}

		// CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getClientIP extracts client IP from request
func (dm *DebugManager) getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fall back to RemoteAddr
	return strings.Split(r.RemoteAddr, ":")[0]
}

// handleHome serves the main debug UI
func (dm *DebugManager) handleHome(w http.ResponseWriter, r *http.Request) {
	html := dm.generateDebugHTML()
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// handleMetrics returns current metrics as JSON
func (dm *DebugManager) handleMetrics(w http.ResponseWriter, r *http.Request) {
	metrics := dm.GetMetrics()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

// handleEvents returns recent events as JSON
func (dm *DebugManager) handleEvents(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 100 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	events := dm.GetRecentEvents(limit)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"events": events,
		"total":  len(events),
	})
}

// handleConfig returns debug configuration
func (dm *DebugManager) handleConfig(w http.ResponseWriter, r *http.Request) {
	config := dm.GetConfig()

	// Remove sensitive information
	config.AuthToken = "***"

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// handleSessions returns session information
func (dm *DebugManager) handleSessions(w http.ResponseWriter, r *http.Request) {
	// This would integrate with actual session manager
	sessions := map[string]interface{}{
		"active_sessions": dm.GetMetrics().ActiveSessions,
		"total_sessions":  "N/A", // Would be implemented with session manager
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

// handleProviders returns provider information
func (dm *DebugManager) handleProviders(w http.ResponseWriter, r *http.Request) {
	metrics := dm.GetMetrics()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"providers": metrics.ProviderStats,
	})
}

// handleSecurity returns security information
func (dm *DebugManager) handleSecurity(w http.ResponseWriter, r *http.Request) {
	metrics := dm.GetMetrics()

	security := map[string]interface{}{
		"security_events":   metrics.SecurityEvents,
		"blocked_requests":  metrics.BlockedRequests,
		"threat_detections": metrics.ThreatDetections,
	}

	// Add security events from recent events
	events := dm.GetRecentEvents(50)
	securityEvents := make([]DebugEvent, 0)
	for _, event := range events {
		if event.Type == "security" {
			securityEvents = append(securityEvents, event)
		}
	}
	security["recent_events"] = securityEvents

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(security)
}

// handleHealth returns system health information
func (dm *DebugManager) handleHealth(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	health := map[string]interface{}{
		"status":            "healthy",
		"uptime":            time.Since(dm.GetMetrics().StartTime).String(),
		"memory_usage":      m.Alloc,
		"total_alloc":       m.TotalAlloc,
		"goroutines":        runtime.NumGoroutine(),
		"gc_cycles":         m.NumGC,
		"debug_running":     dm.IsRunning(),
		"redis_connected":   dm.redisClient != nil,
		"websocket_clients": len(dm.clients),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// handleWebSocket handles WebSocket connections for real-time updates
func (dm *DebugManager) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Check connection limit
	dm.clientsMu.RLock()
	clientCount := len(dm.clients)
	dm.clientsMu.RUnlock()

	if clientCount >= dm.config.MaxConcurrentConns {
		http.Error(w, "Too many connections", http.StatusTooManyRequests)
		return
	}

	conn, err := dm.upgrader.Upgrade(w, r, nil)
	if err != nil {
		dm.logger.Error("WebSocket upgrade failed", zap.Error(err))
		return
	}

	// Add client
	dm.clientsMu.Lock()
	dm.clients[conn] = true
	dm.clientsMu.Unlock()

	dm.logger.Info("WebSocket client connected",
		zap.String("remote_addr", r.RemoteAddr),
		zap.Int("total_clients", len(dm.clients)))

	// Send initial data
	go func() {
		// Send current metrics
		metrics := dm.GetMetrics()
		metricsMsg, _ := json.Marshal(map[string]interface{}{
			"type": "initial_metrics",
			"data": metrics,
		})
		conn.WriteMessage(websocket.TextMessage, metricsMsg)

		// Send recent events
		events := dm.GetRecentEvents(20)
		eventsMsg, _ := json.Marshal(map[string]interface{}{
			"type": "initial_events",
			"data": events,
		})
		conn.WriteMessage(websocket.TextMessage, eventsMsg)
	}()

	// Handle client messages (ping/pong, subscriptions, etc.)
	go dm.handleWebSocketClient(conn)
}

// handleWebSocketClient handles individual WebSocket client
func (dm *DebugManager) handleWebSocketClient(conn *websocket.Conn) {
	defer func() {
		dm.clientsMu.Lock()
		delete(dm.clients, conn)
		dm.clientsMu.Unlock()
		conn.Close()

		dm.logger.Info("WebSocket client disconnected",
			zap.Int("remaining_clients", len(dm.clients)))

		if r := recover(); r != nil {
			dm.logger.Error("panic in WebSocket client handler", zap.Any("panic", r))
		}
	}()

	// Set ping/pong handlers
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Ping client periodically
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	go func() {
		for range ticker.C {
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}()

	// Read client messages
	for {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		messageType, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				dm.logger.Error("WebSocket error", zap.Error(err))
			}
			break
		}

		if messageType == websocket.TextMessage {
			dm.handleWebSocketMessage(conn, message)
		}
	}
}

// handleWebSocketMessage handles WebSocket messages from clients
func (dm *DebugManager) handleWebSocketMessage(conn *websocket.Conn, message []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		return
	}

	msgType, ok := msg["type"].(string)
	if !ok {
		return
	}

	switch msgType {
	case "subscribe":
		// Handle subscription to specific event types
		if channels, ok := msg["channels"].([]interface{}); ok {
			dm.logger.Debug("client subscribed to channels", zap.Any("channels", channels))
			// Store subscription preferences (would be implemented)
		}

	case "get_metrics":
		// Send current metrics
		metrics := dm.GetMetrics()
		response, _ := json.Marshal(map[string]interface{}{
			"type": "metrics",
			"data": metrics,
		})
		conn.WriteMessage(websocket.TextMessage, response)

	case "get_events":
		// Send recent events
		limit := 50
		if l, ok := msg["limit"].(float64); ok {
			limit = int(l)
		}

		events := dm.GetRecentEvents(limit)
		response, _ := json.Marshal(map[string]interface{}{
			"type": "events",
			"data": events,
		})
		conn.WriteMessage(websocket.TextMessage, response)

	case "clear_events":
		// Clear events (would be implemented with proper authorization)
		dm.logger.Info("client requested to clear events")

	default:
		dm.logger.Debug("unknown WebSocket message type", zap.String("type", msgType))
	}
}

// handleStatic serves static assets (CSS, JS, images)
func (dm *DebugManager) handleStatic(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/static/")

	switch {
	case strings.HasSuffix(path, ".css"):
		w.Header().Set("Content-Type", "text/css")
		w.Write([]byte(dm.getDebugCSS()))
	case strings.HasSuffix(path, ".js"):
		w.Header().Set("Content-Type", "application/javascript")
		w.Write([]byte(dm.getDebugJS()))
	default:
		http.NotFound(w, r)
	}
}

// generateDebugHTML generates the main debug UI HTML
func (dm *DebugManager) generateDebugHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Kattie Debug UI</title>
    <link rel="stylesheet" href="/static/debug.css">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.0.0/css/all.min.css" rel="stylesheet">
</head>
<body>
    <div id="debug-app">
        <!-- Header -->
        <header class="debug-header">
            <div class="header-content">
                <h1><i class="fas fa-bug"></i> Kattie Debug UI</h1>
                <div class="header-stats">
                    <div class="stat">
                        <span class="stat-value" id="uptime">Loading...</span>
                        <span class="stat-label">Uptime</span>
                    </div>
                    <div class="stat">
                        <span class="stat-value" id="total-requests">0</span>
                        <span class="stat-label">Total Requests</span>
                    </div>
                    <div class="stat connection-status" id="connection-status">
                        <i class="fas fa-circle"></i>
                        <span>Connecting...</span>
                    </div>
                </div>
            </div>
        </header>

        <!-- Navigation -->
        <nav class="debug-nav">
            <button class="nav-btn active" data-tab="overview">
                <i class="fas fa-tachometer-alt"></i> Overview
            </button>
            <button class="nav-btn" data-tab="chat-trace">
                <i class="fas fa-comments"></i> Chat Trace
            </button>
            <button class="nav-btn" data-tab="intents">
                <i class="fas fa-cogs"></i> Intents
            </button>
            <button class="nav-btn" data-tab="middleware">
                <i class="fas fa-layer-group"></i> Middleware
            </button>
            <button class="nav-btn" data-tab="security">
                <i class="fas fa-shield-alt"></i> Security
            </button>
            <button class="nav-btn" data-tab="providers">
                <i class="fas fa-server"></i> Providers
            </button>
            <button class="nav-btn" data-tab="events">
                <i class="fas fa-list"></i> Events
            </button>
        </nav>

        <!-- Main Content -->
        <main class="debug-main">
            <!-- Overview Tab -->
            <div id="overview" class="tab-content active">
                <div class="metrics-grid">
                    <div class="metric-card">
                        <h3><i class="fas fa-chart-line"></i> Performance</h3>
                        <div class="metric-row">
                            <span>Avg Response Time:</span>
                            <span id="avg-response-time">0ms</span>
                        </div>
                        <div class="metric-row">
                            <span>Success Rate:</span>
                            <span id="success-rate">100%</span>
                        </div>
                        <div class="metric-row">
                            <span>Active Sessions:</span>
                            <span id="active-sessions">0</span>
                        </div>
                    </div>

                    <div class="metric-card">
                        <h3><i class="fas fa-coins"></i> Token Usage</h3>
                        <div class="metric-row">
                            <span>Total Tokens:</span>
                            <span id="total-tokens">0</span>
                        </div>
                        <div class="metric-row">
                            <span>Estimated Cost:</span>
                            <span id="token-cost">$0.00</span>
                        </div>
                    </div>

                    <div class="metric-card">
                        <h3><i class="fas fa-shield-alt"></i> Security</h3>
                        <div class="metric-row">
                            <span>Security Events:</span>
                            <span id="security-events">0</span>
                        </div>
                        <div class="metric-row">
                            <span>Blocked Requests:</span>
                            <span id="blocked-requests">0</span>
                        </div>
                        <div class="metric-row">
                            <span>Threat Detections:</span>
                            <span id="threat-detections">0</span>
                        </div>
                    </div>

                    <div class="metric-card">
                        <h3><i class="fas fa-microchip"></i> System</h3>
                        <div class="metric-row">
                            <span>Memory Usage:</span>
                            <span id="memory-usage">0 MB</span>
                        </div>
                        <div class="metric-row">
                            <span>Goroutines:</span>
                            <span id="goroutines">0</span>
                        </div>
                        <div class="metric-row">
                            <span>WebSocket Clients:</span>
                            <span id="ws-clients">0</span>
                        </div>
                    </div>
                </div>

                <!-- Real-time Chart -->
                <div class="chart-container">
                    <h3><i class="fas fa-chart-area"></i> Real-time Activity</h3>
                    <canvas id="activity-chart" width="800" height="300"></canvas>
                </div>
            </div>

            <!-- Chat Trace Tab -->
            <div id="chat-trace" class="tab-content">
                <div class="trace-controls">
                    <button id="clear-trace" class="btn btn-secondary">
                        <i class="fas fa-trash"></i> Clear Trace
                    </button>
                    <label>
                        <input type="checkbox" id="auto-scroll" checked> Auto-scroll
                    </label>
                </div>
                <div class="trace-container" id="trace-container">
                    <!-- Real-time trace data will be inserted here -->
                </div>
            </div>

            <!-- Intents Tab -->
            <div id="intents" class="tab-content">
                <div class="intents-stats">
                    <h3><i class="fas fa-cogs"></i> Intent Execution Statistics</h3>
                    <div id="intents-list">
                        <!-- Intent statistics will be loaded here -->
                    </div>
                </div>
            </div>

            <!-- Middleware Tab -->
            <div id="middleware" class="tab-content">
                <div class="middleware-chain">
                    <h3><i class="fas fa-layer-group"></i> Middleware Chain Execution</h3>
                    <div id="middleware-list">
                        <!-- Middleware execution data will be loaded here -->
                    </div>
                </div>
            </div>

            <!-- Security Tab -->
            <div id="security" class="tab-content">
                <div class="security-overview">
                    <h3><i class="fas fa-shield-alt"></i> Security Events</h3>
                    <div id="security-events-list">
                        <!-- Security events will be loaded here -->
                    </div>
                </div>
            </div>

            <!-- Providers Tab -->
            <div id="providers" class="tab-content">
                <div class="providers-stats">
                    <h3><i class="fas fa-server"></i> LLM Providers Performance</h3>
                    <div id="providers-list">
                        <!-- Provider statistics will be loaded here -->
                    </div>
                </div>
            </div>

            <!-- Events Tab -->
            <div id="events" class="tab-content">
                <div class="events-controls">
                    <select id="event-filter">
                        <option value="all">All Events</option>
                        <option value="chat">Chat</option>
                        <option value="intent">Intent</option>
                        <option value="middleware">Middleware</option>
                        <option value="security">Security</option>
                        <option value="provider">Provider</option>
                    </select>
                    <button id="refresh-events" class="btn btn-primary">
                        <i class="fas fa-sync"></i> Refresh
                    </button>
                </div>
                <div class="events-list" id="events-list">
                    <!-- Events will be loaded here -->
                </div>
            </div>
        </main>
    </div>

    <script src="/static/debug.js"></script>
</body>
</html>`
}

// getDebugCSS returns the CSS for debug UI
func (dm *DebugManager) getDebugCSS() string {
	return `
/* Kattie Debug UI Styles */
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
    background: #0a0a0a;
    color: #e0e0e0;
    overflow-x: hidden;
}

/* Header */
.debug-header {
    background: linear-gradient(135deg, #1a1a2e, #16213e);
    padding: 1rem 2rem;
    border-bottom: 2px solid #00d4ff;
    box-shadow: 0 2px 10px rgba(0, 212, 255, 0.3);
}

.header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
    max-width: 1400px;
    margin: 0 auto;
}

.debug-header h1 {
    color: #00d4ff;
    font-size: 1.8rem;
    font-weight: 300;
}

.debug-header h1 i {
    margin-right: 0.5rem;
    animation: pulse 2s infinite;
}

@keyframes pulse {
    0%, 100% { opacity: 1; }
    50% { opacity: 0.5; }
}

.header-stats {
    display: flex;
    gap: 2rem;
    align-items: center;
}

.stat {
    text-align: center;
}

.stat-value {
    display: block;
    font-size: 1.2rem;
    font-weight: bold;
    color: #00ff88;
}

.stat-label {
    font-size: 0.8rem;
    color: #888;
}

.connection-status {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.3rem 0.8rem;
    border-radius: 20px;
    background: rgba(255, 255, 255, 0.1);
}

.connection-status.connected i {
    color: #00ff88;
    animation: blink 1s infinite;
}

.connection-status.disconnected i {
    color: #ff4757;
}

@keyframes blink {
    0%, 50% { opacity: 1; }
    51%, 100% { opacity: 0.3; }
}

/* Navigation */
.debug-nav {
    background: #1a1a2e;
    padding: 0 2rem;
    display: flex;
    gap: 1px;
    border-bottom: 1px solid #333;
}

.nav-btn {
    background: transparent;
    border: none;
    color: #888;
    padding: 1rem 1.5rem;
    cursor: pointer;
    transition: all 0.3s ease;
    border-bottom: 3px solid transparent;
    font-size: 0.9rem;
}

.nav-btn:hover {
    color: #00d4ff;
    background: rgba(0, 212, 255, 0.1);
}

.nav-btn.active {
    color: #00d4ff;
    border-bottom-color: #00d4ff;
    background: rgba(0, 212, 255, 0.1);
}

.nav-btn i {
    margin-right: 0.5rem;
}

/* Main Content */
.debug-main {
    padding: 2rem;
    max-width: 1400px;
    margin: 0 auto;
}

.tab-content {
    display: none;
}

.tab-content.active {
    display: block;
    animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
    from { opacity: 0; transform: translateY(10px); }
    to { opacity: 1; transform: translateY(0); }
}

/* Metrics Grid */
.metrics-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 1.5rem;
    margin-bottom: 2rem;
}

.metric-card {
    background: linear-gradient(135deg, #1e1e1e, #2a2a2a);
    border: 1px solid #333;
    border-radius: 10px;
    padding: 1.5rem;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.3);
    transition: transform 0.3s ease, box-shadow 0.3s ease;
}

.metric-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 6px 20px rgba(0, 212, 255, 0.2);
    border-color: #00d4ff;
}

.metric-card h3 {
    color: #00d4ff;
    margin-bottom: 1rem;
    font-size: 1.1rem;
    font-weight: 500;
}

.metric-card h3 i {
    margin-right: 0.5rem;
}

.metric-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.8rem;
    padding: 0.5rem 0;
    border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.metric-row:last-child {
    border-bottom: none;
    margin-bottom: 0;
}

.metric-row span:last-child {
    color: #00ff88;
    font-weight: bold;
}

/* Chart Container */
.chart-container {
    background: linear-gradient(135deg, #1e1e1e, #2a2a2a);
    border: 1px solid #333;
    border-radius: 10px;
    padding: 1.5rem;
    margin-top: 2rem;
}

.chart-container h3 {
    color: #00d4ff;
    margin-bottom: 1rem;
}

#activity-chart {
    width: 100%;
    height: 300px;
    background: #0a0a0a;
    border-radius: 5px;
}

/* Trace Container */
.trace-controls {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 1rem;
    padding: 1rem;
    background: rgba(255, 255, 255, 0.05);
    border-radius: 5px;
}

.trace-container {
    background: #0a0a0a;
    border: 1px solid #333;
    border-radius: 10px;
    height: 600px;
    overflow-y: auto;
    padding: 1rem;
    font-family: 'Courier New', monospace;
    font-size: 0.9rem;
}

.trace-entry {
    margin-bottom: 1rem;
    padding: 0.8rem;
    border-left: 3px solid #00d4ff;
    background: rgba(0, 212, 255, 0.1);
    border-radius: 0 5px 5px 0;
}

.trace-entry.error {
    border-left-color: #ff4757;
    background: rgba(255, 71, 87, 0.1);
}

.trace-entry.success {
    border-left-color: #00ff88;
    background: rgba(0, 255, 136, 0.1);
}

.trace-timestamp {
    color: #888;
    font-size: 0.8rem;
}

.trace-message {
    margin-top: 0.3rem;
    color: #e0e0e0;
}

.trace-duration {
    color: #00d4ff;
    font-weight: bold;
    float: right;
}

/* Events List */
.events-controls {
    display: flex;
    gap: 1rem;
    margin-bottom: 1rem;
    align-items: center;
}

.events-list {
    background: #0a0a0a;
    border: 1px solid #333;
    border-radius: 10px;
    max-height: 600px;
    overflow-y: auto;
}

.event-item {
    padding: 1rem;
    border-bottom: 1px solid #333;
    transition: background 0.3s ease;
}

.event-item:hover {
    background: rgba(0, 212, 255, 0.1);
}

.event-item:last-child {
    border-bottom: none;
}

.event-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.5rem;
}

.event-type {
    color: #00d4ff;
    font-weight: bold;
    text-transform: uppercase;
    font-size: 0.8rem;
}

.event-timestamp {
    color: #888;
    font-size: 0.8rem;
}

.event-message {
    color: #e0e0e0;
    margin-bottom: 0.5rem;
}

.event-details {
    font-size: 0.8rem;
    color: #aaa;
}

/* Buttons */
.btn {
    padding: 0.5rem 1rem;
    border: none;
    border-radius: 5px;
    cursor: pointer;
    font-size: 0.9rem;
    transition: all 0.3s ease;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
}

.btn-primary {
    background: #00d4ff;
    color: #000;
}

.btn-primary:hover {
    background: #00b8e6;
    box-shadow: 0 2px 10px rgba(0, 212, 255, 0.3);
}

.btn-secondary {
    background: #333;
    color: #e0e0e0;
}

.btn-secondary:hover {
    background: #444;
}

/* Form Elements */
select {
    background: #333;
    color: #e0e0e0;
    border: 1px solid #555;
    border-radius: 5px;
    padding: 0.5rem;
}

input[type="checkbox"] {
    margin-right: 0.5rem;
}

/* Provider and Intent Lists */
.providers-list, .intents-list, .middleware-list, .security-events-list {
    display: grid;
    gap: 1rem;
}

.provider-card, .intent-card, .middleware-card, .security-event-card {
    background: linear-gradient(135deg, #1e1e1e, #2a2a2a);
    border: 1px solid #333;
    border-radius: 10px;
    padding: 1.5rem;
    transition: transform 0.3s ease;
}

.provider-card:hover, .intent-card:hover, .middleware-card:hover {
    transform: translateY(-2px);
    border-color: #00d4ff;
}

.provider-card h4, .intent-card h4, .middleware-card h4 {
    color: #00d4ff;
    margin-bottom: 1rem;
}

.provider-metrics, .intent-metrics, .middleware-metrics {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
    gap: 1rem;
}

.metric {
    text-align: center;
}

.metric-value {
    display: block;
    font-size: 1.2rem;
    font-weight: bold;
    color: #00ff88;
}

.metric-label {
    font-size: 0.8rem;
    color: #888;
}

/* Responsive Design */
@media (max-width: 768px) {
    .debug-header {
        padding: 1rem;
    }
    
    .header-content {
        flex-direction: column;
        gap: 1rem;
    }
    
    .header-stats {
        gap: 1rem;
    }
    
    .debug-nav {
        padding: 0 1rem;
        overflow-x: auto;
    }
    
    .debug-main {
        padding: 1rem;
    }
    
    .metrics-grid {
        grid-template-columns: 1fr;
    }
}

/* Scrollbars */
::-webkit-scrollbar {
    width: 8px;
}

::-webkit-scrollbar-track {
    background: #1a1a1a;
}

::-webkit-scrollbar-thumb {
    background: #00d4ff;
    border-radius: 4px;
}

::-webkit-scrollbar-thumb:hover {
    background: #00b8e6;
}
`
}

// getDebugJS returns the JavaScript for debug UI
func (dm *DebugManager) getDebugJS() string {
	return `
// Kattie Debug UI JavaScript
class DebugUI {
    constructor() {
        this.ws = null;
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 5;
        this.reconnectDelay = 1000;
        this.currentTab = 'overview';
        this.autoScroll = true;
        
        this.init();
    }
    
    init() {
        this.setupTabNavigation();
        this.setupEventListeners();
        this.connectWebSocket();
        this.startMetricsUpdater();
    }
    
    setupTabNavigation() {
        const navButtons = document.querySelectorAll('.nav-btn');
        const tabContents = document.querySelectorAll('.tab-content');
        
        navButtons.forEach(btn => {
            btn.addEventListener('click', () => {
                const tab = btn.dataset.tab;
                
                // Update nav buttons
                navButtons.forEach(b => b.classList.remove('active'));
                btn.classList.add('active');
                
                // Update tab contents
                tabContents.forEach(content => {
                    content.classList.remove('active');
                });
                document.getElementById(tab).classList.add('active');
                
                this.currentTab = tab;
                this.loadTabData(tab);
            });
        });
    }
    
    setupEventListeners() {
        // Clear trace button
        document.getElementById('clear-trace').addEventListener('click', () => {
            document.getElementById('trace-container').innerHTML = '';
        });
        
        // Auto-scroll toggle
        document.getElementById('auto-scroll').addEventListener('change', (e) => {
            this.autoScroll = e.target.checked;
        });
        
        // Refresh events button
        document.getElementById('refresh-events').addEventListener('click', () => {
            this.loadEvents();
        });
        
        // Event filter
        document.getElementById('event-filter').addEventListener('change', () => {
            this.loadEvents();
        });
    }
    
    connectWebSocket() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = protocol + '//' + window.location.host + '/ws';
        
        try {
            this.ws = new WebSocket(wsUrl);
            
            this.ws.onopen = () => {
                console.log('WebSocket connected');
                this.reconnectAttempts = 0;
                this.updateConnectionStatus(true);
            };
            
            this.ws.onmessage = (event) => {
                const message = JSON.parse(event.data);
                this.handleWebSocketMessage(message);
            };
            
            this.ws.onclose = () => {
                console.log('WebSocket disconnected');
                this.updateConnectionStatus(false);
                this.attemptReconnect();
            };
            
            this.ws.onerror = (error) => {
                console.error('WebSocket error:', error);
                this.updateConnectionStatus(false);
            };
            
        } catch (error) {
            console.error('Failed to connect WebSocket:', error);
            this.updateConnectionStatus(false);
            this.attemptReconnect();
        }
    }
    
    attemptReconnect() {
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++;
            console.log('Attempting to reconnect... (${this.reconnectAttempts}/${this.maxReconnectAttempts})');
            
            setTimeout(() => {
                this.connectWebSocket();
            }, this.reconnectDelay * this.reconnectAttempts);
        }
    }
    
    handleWebSocketMessage(message) {
        switch (message.type) {
            case 'event':
                this.handleEvent(message.data);
                break;
            case 'metrics':
            case 'initial_metrics':
                this.updateMetrics(message.data);
                break;
            case 'initial_events':
                this.loadInitialEvents(message.data);
                break;
        }
    }
    
    handleEvent(event) {
        // Add to trace if chat trace tab is active
        if (this.currentTab === 'chat-trace') {
            this.addTraceEntry(event);
        }
        
        // Update events list
        if (this.currentTab === 'events') {
            this.addEventToList(event);
        }
    }
    
    updateMetrics(metrics) {
        // Update header stats
        const uptime = this.formatDuration(Date.now() - new Date(metrics.start_time).getTime());
        document.getElementById('uptime').textContent = uptime;
        document.getElementById('total-requests').textContent = metrics.total_requests || 0;
        
        // Update overview metrics
        document.getElementById('avg-response-time').textContent = 
            this.formatDuration(metrics.avg_response_time / 1000000) || '0ms';
        
        const successRate = metrics.total_requests > 0 ? 
            ((metrics.successful_chats / metrics.total_requests) * 100).toFixed(1) : 100;
        document.getElementById('success-rate').textContent = successRate + '%';
        
        document.getElementById('active-sessions').textContent = metrics.active_sessions || 0;
        document.getElementById('total-tokens').textContent = metrics.tokens_used || 0;
        document.getElementById('token-cost').textContent = '$' + (metrics.token_cost || 0).toFixed(2);
        
        document.getElementById('security-events').textContent = metrics.security_events || 0;
        document.getElementById('blocked-requests').textContent = metrics.blocked_requests || 0;
        document.getElementById('threat-detections').textContent = metrics.threat_detections || 0;
        
        document.getElementById('memory-usage').textContent = 
            this.formatBytes(metrics.memory_usage || 0);
        document.getElementById('goroutines').textContent = metrics.goroutines || 0;
        
        const wsClients = document.querySelectorAll('#ws-clients');
        wsClients.forEach(el => el.textContent = this.getWebSocketClientCount());
    }
    
    addTraceEntry(event) {
        const container = document.getElementById('trace-container');
        const entry = document.createElement('div');
        entry.className = 'trace-entry ' + (event.success ? 'success' : 'error');
        
        entry.innerHTML = 
            '<div class="trace-timestamp">' + new Date(event.timestamp).toLocaleTimeString() + '</div>' +
            '<div class="trace-message">' + this.escapeHtml(event.message) + '</div>' +
            (event.duration ? '<div class="trace-duration">' + this.formatDuration(event.duration / 1000000) + '</div>' : '');
        
        container.appendChild(entry);
        
        if (this.autoScroll) {
            container.scrollTop = container.scrollHeight;
        }
    }
    
    addEventToList(event) {
        const eventsList = document.getElementById('events-list');
        const eventItem = document.createElement('div');
        eventItem.className = 'event-item';
        
        eventItem.innerHTML = 
            '<div class="event-header">' +
                '<span class="event-type">' + event.type + '</span>' +
                '<span class="event-timestamp">' + new Date(event.timestamp).toLocaleString() + '</span>' +
            '</div>' +
            '<div class="event-message">' + this.escapeHtml(event.message) + '</div>' +
            (event.error ? '<div class="event-details">Error: ' + this.escapeHtml(event.error) + '</div>' : '') +
            (event.duration ? '<div class="event-details">Duration: ' + this.formatDuration(event.duration / 1000000) + '</div>' : '');
        
        eventsList.insertBefore(eventItem, eventsList.firstChild);
        
        // Limit number of events shown
        while (eventsList.children.length > 100) {
            eventsList.removeChild(eventsList.lastChild);
        }
    }
    
    loadTabData(tab) {
        switch (tab) {
            case 'events':
                this.loadEvents();
                break;
            case 'providers':
                this.loadProviders();
                break;
            case 'security':
                this.loadSecurity();
                break;
        }
    }
    
    loadEvents() {
        fetch('/api/events?limit=100')
            .then(response => response.json())
            .then(data => {
                const eventsList = document.getElementById('events-list');
                eventsList.innerHTML = '';
                
                const filter = document.getElementById('event-filter').value;
                const events = filter === 'all' ? data.events : 
                    data.events.filter(event => event.type === filter);
                
                events.forEach(event => {
                    this.addEventToList(event);
                });
            })
            .catch(error => console.error('Failed to load events:', error));
    }
    
    loadProviders() {
        fetch('/api/providers')
            .then(response => response.json())
            .then(data => {
                const providersList = document.getElementById('providers-list');
                providersList.innerHTML = '';
                
                Object.values(data.providers || {}).forEach(provider => {
                    const providerCard = document.createElement('div');
                    providerCard.className = 'provider-card';
                    
                    providerCard.innerHTML = 
                        '<h4>' + provider.name + '</h4>' +
                        '<div class="provider-metrics">' +
                            '<div class="metric">' +
                                '<span class="metric-value">' + provider.request_count + '</span>' +
                                '<span class="metric-label">Requests</span>' +
                            '</div>' +
                            '<div class="metric">' +
                                '<span class="metric-value">' + (provider.success_count / provider.request_count * 100).toFixed(1) + '%</span>' +
                                '<span class="metric-label">Success Rate</span>' +
                            '</div>' +
                            '<div class="metric">' +
                                '<span class="metric-value">' + this.formatDuration(provider.avg_response_time / 1000000) + '</span>' +
                                '<span class="metric-label">Avg Time</span>' +
                            '</div>' +
                            '<div class="metric">' +
                                '<span class="metric-value">' + provider.tokens_used + '</span>' +
                                '<span class="metric-label">Tokens</span>' +
                            '</div>' +
                        '</div>';
                    
                    providersList.appendChild(providerCard);
                });
            })
            .catch(error => console.error('Failed to load providers:', error));
    }
    
    loadSecurity() {
        fetch('/api/security')
            .then(response => response.json())
            .then(data => {
                const securityList = document.getElementById('security-events-list');
                securityList.innerHTML = '';
                
                (data.recent_events || []).forEach(event => {
                    const eventCard = document.createElement('div');
                    eventCard.className = 'security-event-card';
                    
                    eventCard.innerHTML = 
                        '<h4>' + event.category + '</h4>' +
                        '<div class="event-message">' + this.escapeHtml(event.message) + '</div>' +
                        '<div class="event-timestamp">' + new Date(event.timestamp).toLocaleString() + '</div>';
                    
                    securityList.appendChild(eventCard);
                });
            })
            .catch(error => console.error('Failed to load security:', error));
    }
    
    loadInitialEvents(events) {
        events.forEach(event => {
            if (this.currentTab === 'events') {
                this.addEventToList(event);
            }
        });
    }
    
    updateConnectionStatus(connected) {
        const status = document.getElementById('connection-status');
        if (connected) {
            status.className = 'connection-status connected';
            status.innerHTML = '<i class="fas fa-circle"></i><span>Connected</span>';
        } else {
            status.className = 'connection-status disconnected';
            status.innerHTML = '<i class="fas fa-circle"></i><span>Disconnected</span>';
        }
    }
    
    startMetricsUpdater() {
        // Request metrics periodically if WebSocket is not available
        setInterval(() => {
            if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
                fetch('/api/metrics')
                    .then(response => response.json())
                    .then(metrics => this.updateMetrics(metrics))
                    .catch(error => console.error('Failed to fetch metrics:', error));
            }
        }, 5000);
    }
    
    getWebSocketClientCount() {
        // This would be provided by the server
        return 1; // Placeholder
    }
    
    formatDuration(ms) {
        if (ms < 1000) {
            return Math.round(ms) + 'ms';
        } else if (ms < 60000) {
            return (ms / 1000).toFixed(1) + 's';
        } else if (ms < 3600000) {
            return Math.floor(ms / 60000) + 'm ' + Math.floor((ms % 60000) / 1000) + 's';
        } else {
            return Math.floor(ms / 3600000) + 'h ' + Math.floor((ms % 3600000) / 60000) + 'm';
        }
    }
    
    formatBytes(bytes) {
        if (bytes === 0) return '0 B';
        const k = 1024;
        const sizes = ['B', 'KB', 'MB', 'GB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
    }
    
    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
}

// Initialize Debug UI when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    new DebugUI();
});
`
}
