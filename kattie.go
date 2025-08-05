package kattie

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Kattie is the main struct for the LLM wrapper
type Kattie struct {
	config            Config
	logger            *zap.Logger
	redisClient       *redis.Client
	providerManager   *ProviderManager
	usageTracker      *UsageTracker      // Tracks token usage and analytics
	intentManager     *IntentManager     // Manages custom intents and tool calls
	middlewareManager *MiddlewareManager // Manages middleware chain and execution
	securityManager   *SecurityManager   // Manages advanced security features
	debugManager      *DebugManager      // Manages debug system and web UI
}

// Config holds the configuration for Kattie
type Config struct {
	// Redis configuration
	Redis RedisConfig `json:"redis" yaml:"redis"`

	// Provider configurations
	Providers []ProviderConfig `json:"providers" yaml:"providers"`

	// Session configuration
	Session SessionConfig `json:"session" yaml:"session"`

	// Usage tracking configuration
	Usage UsageConfig `json:"usage" yaml:"usage"`

	// Intent system configuration
	Intent IntentConfig `json:"intent" yaml:"intent"`

	// Middleware system configuration
	Middleware MiddlewareSystemConfig `json:"middleware" yaml:"middleware"`

	// Security system configuration
	Security SecurityConfig `json:"security" yaml:"security"`

	// Debug system configuration
	Debug DebugConfig `json:"debug" yaml:"debug"`
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Address  string `json:"address" yaml:"address"`
	Password string `json:"password" yaml:"password"`
	DB       int    `json:"db" yaml:"db"`
}

// SessionConfig holds session management configuration
type SessionConfig struct {
	TTL         time.Duration `json:"ttl" yaml:"ttl"`
	MaxMessages int           `json:"max_messages" yaml:"max_messages"`
	Prefix      string        `json:"prefix" yaml:"prefix"`
}

// SecurityConfig holds advanced security configuration - moved to security.go

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	RequestsPerMinute int `json:"requests_per_minute" yaml:"requests_per_minute"`
	RequestsPerHour   int `json:"requests_per_hour" yaml:"requests_per_hour"`
	RequestsPerDay    int `json:"requests_per_day" yaml:"requests_per_day"`
}

// MiddlewareSystemConfig holds middleware system configuration
type MiddlewareSystemConfig struct {
	Enabled                 bool      `json:"enabled" yaml:"enabled"`
	EnableBuiltinAuth       bool      `json:"enable_builtin_auth" yaml:"enable_builtin_auth"`
	EnableBuiltinRateLimit  bool      `json:"enable_builtin_rate_limit" yaml:"enable_builtin_rate_limit"`
	EnableBuiltinLogging    bool      `json:"enable_builtin_logging" yaml:"enable_builtin_logging"`
	EnableBuiltinValidation bool      `json:"enable_builtin_validation" yaml:"enable_builtin_validation"`
	EnableBuiltinTiming     bool      `json:"enable_builtin_timing" yaml:"enable_builtin_timing"`
	GlobalRateLimit         RateLimit `json:"global_rate_limit" yaml:"global_rate_limit"`
	RequireAuth             bool      `json:"require_auth" yaml:"require_auth"`
	LogParameters           bool      `json:"log_parameters" yaml:"log_parameters"`
	LogResponse             bool      `json:"log_response" yaml:"log_response"`
	ContinueOnError         bool      `json:"continue_on_error" yaml:"continue_on_error"`
	MaxErrors               int       `json:"max_errors" yaml:"max_errors"`
}

// DefaultMiddlewareConfig returns default middleware configuration
func DefaultMiddlewareConfig() MiddlewareSystemConfig {
	return MiddlewareSystemConfig{
		Enabled:                 true,
		EnableBuiltinAuth:       false, // Disable by default
		EnableBuiltinRateLimit:  true,
		EnableBuiltinLogging:    true,
		EnableBuiltinValidation: true,
		EnableBuiltinTiming:     true,
		GlobalRateLimit: RateLimit{
			Requests: 100,
			Window:   time.Minute,
			Enabled:  true,
		},
		RequireAuth:     false,
		LogParameters:   false, // Don't log parameters by default for privacy
		LogResponse:     false,
		ContinueOnError: false,
		MaxErrors:       5,
	}
}

// New creates a new Kattie instance
func New(config Config) (*Kattie, error) {
	// Initialize logger
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}

	// Initialize Redis client
	var redisClient *redis.Client
	if config.Redis.Address != "" {
		redisClient = redis.NewClient(&redis.Options{
			Addr:     config.Redis.Address,
			Password: config.Redis.Password,
			DB:       config.Redis.DB,
		})

		// Test Redis connection
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := redisClient.Ping(ctx).Err(); err != nil {
			logger.Warn("Redis connection failed", zap.Error(err))
		}
	}

	// Set default session configuration
	if config.Session.TTL == 0 {
		config.Session.TTL = 3 * time.Hour
	}
	if config.Session.MaxMessages == 0 {
		config.Session.MaxMessages = 100
	}
	if config.Session.Prefix == "" {
		config.Session.Prefix = "kattie:session:"
	}

	// Set default usage configuration
	if config.Usage.RedisPrefix == "" {
		config.Usage = DefaultUsageConfig()
	}

	// Set default intent configuration
	if !config.Intent.Enabled && config.Intent.MaxExecutionTime == 0 {
		config.Intent = DefaultIntentConfig()
	}

	// Set default middleware configuration
	if !config.Middleware.Enabled && config.Middleware.MaxErrors == 0 {
		config.Middleware = DefaultMiddlewareConfig()
	}

	// Set default security configuration
	if !config.Security.Enabled && config.Security.RedisPrefix == "" {
		config.Security = DefaultSecurityConfig()
	}

	// Set default debug configuration
	if !config.Debug.Enabled && config.Debug.WebPort == 0 {
		config.Debug = DefaultDebugConfig()
	}

	// Initialize usage tracker
	var usageTracker *UsageTracker
	if config.Usage.Enabled {
		usageTracker = NewUsageTracker(config.Usage, redisClient, logger)
		logger.Info("usage tracking enabled",
			zap.Bool("track_sessions", config.Usage.TrackSessions),
			zap.Bool("track_periods", config.Usage.TrackPeriods))
	}

	// Initialize middleware manager first (intent manager may need it)
	var middlewareManager *MiddlewareManager
	if config.Middleware.Enabled {
		middlewareManager = NewMiddlewareManager(logger)
		logger.Info("middleware system enabled",
			zap.Bool("builtin_auth", config.Middleware.EnableBuiltinAuth),
			zap.Bool("builtin_rate_limit", config.Middleware.EnableBuiltinRateLimit),
			zap.Bool("builtin_logging", config.Middleware.EnableBuiltinLogging),
			zap.Bool("require_auth", config.Middleware.RequireAuth))
	}

	// Initialize security manager
	var securityManager *SecurityManager
	if config.Security.Enabled {
		securityManager = NewSecurityManager(config.Security, redisClient, logger)
		logger.Info("security system enabled",
			zap.Bool("ip_blocking", config.Security.EnableIPBlocking),
			zap.Bool("spam_detection", config.Security.EnableSpamDetection),
			zap.Bool("threat_analysis", config.Security.EnableThreatAnalysis),
			zap.Bool("honeypot", config.Security.EnableHoneypot))
	}

	// Initialize intent manager
	var intentManager *IntentManager
	if config.Intent.Enabled {
		intentManager = NewIntentManager(config.Intent, logger, usageTracker, middlewareManager)
		logger.Info("intent system enabled",
			zap.Duration("max_execution_time", config.Intent.MaxExecutionTime),
			zap.Bool("allow_parallel_execution", config.Intent.AllowParallelExecution))
	}

	kattie := &Kattie{
		config:            config,
		logger:            logger,
		redisClient:       redisClient,
		providerManager:   NewProviderManager(),
		usageTracker:      usageTracker,
		intentManager:     intentManager,
		middlewareManager: middlewareManager,
		securityManager:   securityManager,
	}

	// Initialize debug manager after all other systems are ready
	var debugManager *DebugManager
	if config.Debug.Enabled {
		debugManager = NewDebugManager(config.Debug, logger, redisClient, kattie)
		kattie.debugManager = debugManager
		logger.Info("debug system enabled",
			zap.String("host", config.Debug.WebHost),
			zap.Int("port", config.Debug.WebPort),
			zap.Bool("web_ui", config.Debug.EnableWebUI),
			zap.Bool("tracing", config.Debug.EnableTracing))
	}

	// Register built-in middlewares if middleware system is enabled
	if middlewareManager != nil {
		if err := kattie.registerBuiltinMiddlewares(); err != nil {
			logger.Error("failed to register builtin middlewares", zap.Error(err))
			return nil, fmt.Errorf("failed to register builtin middlewares: %w", err)
		}
	}

	// Start debug system if enabled
	if debugManager != nil {
		if err := debugManager.Start(); err != nil {
			logger.Error("failed to start debug system", zap.Error(err))
			// Don't fail initialization if debug system fails to start
		}
	}

	return kattie, nil
}

// NewSession creates a new session with a unique ID
func (k *Kattie) NewSession() string {
	return uuid.New().String()
}

// Chat sends a message and returns the response with session management
func (k *Kattie) Chat(ctx context.Context, sessionID string, userMessage UserMessage, options ...ChatOptions) (*Message, error) {
	// Convert user message to Message
	message := userMessage.ToMessage()

	// Add user message to session
	if err := k.AddMessage(ctx, sessionID, message); err != nil {
		k.logger.Error("failed to add user message to session",
			zap.String("session_id", sessionID),
			zap.Error(err))
	}

	// Get conversation history
	messages, err := k.GetMessages(ctx, sessionID)
	if err != nil {
		k.logger.Error("failed to get session messages",
			zap.String("session_id", sessionID),
			zap.Error(err))
		// Continue without history if Redis fails
		messages = Messages{message}
	}

	// Prepare chat options
	var chatOptions ChatOptions
	if len(options) > 0 {
		chatOptions = options[0]
	}

	// Add available intents as tools if intent system is enabled
	if k.intentManager != nil && k.intentManager.IsEnabled() {
		intentTools := k.intentManager.GetIntentTools()
		if len(intentTools) > 0 {
			chatOptions.Tools = append(chatOptions.Tools, intentTools...)
			// Enable tool calling
			if chatOptions.ToolChoice == "" && len(intentTools) > 0 {
				chatOptions.ToolChoice = "auto"
			}
		}
	}

	// Get providers by priority
	providers := k.providerManager.GetProvidersByPriority()
	if len(providers) == 0 {
		return nil, errors.New("no providers configured")
	}

	// Try providers in order of priority
	var lastErr error
	for _, provider := range providers {
		// Check provider health
		if !provider.IsHealthy(ctx) {
			k.logger.Warn("provider unhealthy, skipping", zap.String("provider", provider.Name()))
			continue
		}

		// Track start time for response time calculation
		startTime := time.Now()

		// Send request to provider
		response, err := provider.Chat(ctx, messages, chatOptions)
		if err != nil {
			k.logger.Error("provider request failed",
				zap.String("provider", provider.Name()),
				zap.Error(err))
			lastErr = err
			continue
		}

		// Calculate response time
		responseTimeMs := time.Since(startTime).Milliseconds()

		// Handle tool calls if present in response
		if len(response.ToolCalls) > 0 && k.intentManager != nil && k.intentManager.IsEnabled() {
			k.logger.Info("processing tool calls",
				zap.Int("tool_call_count", len(response.ToolCalls)),
				zap.String("session_id", sessionID))

			// Execute intents
			executions, intentErr := k.intentManager.ProcessToolCalls(ctx, response.ToolCalls, sessionID)
			if intentErr != nil {
				k.logger.Error("failed to process tool calls",
					zap.Error(intentErr),
					zap.String("session_id", sessionID))
			}

			// Generate tool response messages
			if len(executions) > 0 {
				toolMessages := k.intentManager.GenerateToolResponse(executions)

				// Add tool messages to session
				for _, toolMsg := range toolMessages {
					if err := k.AddMessage(ctx, sessionID, toolMsg); err != nil {
						k.logger.Error("failed to add tool message to session",
							zap.Error(err),
							zap.String("session_id", sessionID))
					}
				}

				// If we have tool executions, we might want to make another LLM call
				// to let the LLM process the tool results and generate a final response
				if k.config.Intent.Enabled {
					// Add tool messages to conversation and make another call
					allMessages := append(messages, *response)
					for _, toolMsg := range toolMessages {
						allMessages = append(allMessages, toolMsg)
					}

					// Make another LLM call to process tool results
					finalOptions := chatOptions
					finalOptions.Tools = nil // Remove tools for final response
					finalOptions.ToolChoice = ""

					finalResponse, finalErr := provider.Chat(ctx, allMessages, finalOptions)
					if finalErr != nil {
						k.logger.Warn("failed to get final response after tool execution",
							zap.Error(finalErr))
						// Continue with original response
					} else {
						// Use final response instead
						response = finalResponse
						responseTimeMs = time.Since(startTime).Milliseconds()
					}
				}
			}
		}

		// Track usage if enabled
		if k.usageTracker != nil {
			// Count tokens in input messages
			inputTokens, _ := provider.CountTokens(messages)

			// Count tokens in output (estimate from response)
			outputMessages := Messages{*response}
			outputTokens, _ := provider.CountTokens(outputMessages)

			// Extract model from response metadata or use default
			model := "unknown"
			if response.Metadata != nil {
				if modelStr, ok := response.Metadata["model"].(string); ok {
					model = modelStr
				}
			}

			usage := TokenUsage{
				InputTokens:    inputTokens,
				OutputTokens:   outputTokens,
				TotalTokens:    inputTokens + outputTokens,
				Provider:       provider.Name(),
				Model:          model,
				SessionID:      sessionID,
				RequestID:      response.ID,
				Timestamp:      startTime,
				ResponseTimeMs: responseTimeMs,
			}

			if err := k.usageTracker.TrackTokenUsage(ctx, usage); err != nil {
				k.logger.Error("failed to track usage",
					zap.Error(err),
					zap.String("session_id", sessionID))
			}
		}

		// Success! Add response to session
		if err := k.AddMessage(ctx, sessionID, *response); err != nil {
			k.logger.Error("failed to add response to session",
				zap.String("session_id", sessionID),
				zap.Error(err))
		}

		// Update session TTL
		if err := k.UpdateSessionTTL(ctx, sessionID); err != nil {
			k.logger.Error("failed to update session TTL",
				zap.String("session_id", sessionID),
				zap.Error(err))
		}

		k.logger.Info("chat completed successfully",
			zap.String("session_id", sessionID),
			zap.String("provider", provider.Name()),
			zap.String("message_id", response.ID),
			zap.Int64("response_time_ms", responseTimeMs))

		return response, nil
	}

	// All providers failed
	if lastErr != nil {
		return nil, fmt.Errorf("all providers failed, last error: %w", lastErr)
	}

	return nil, errors.New("no healthy providers available")
}

// RegisterProvider registers a new LLM provider
func (k *Kattie) RegisterProvider(provider LLMProvider, config ProviderConfig) {
	k.providerManager.RegisterProvider(provider, config)
	k.logger.Info("provider registered",
		zap.String("name", provider.Name()),
		zap.Int("priority", config.Priority))
}

// GetProvider returns a provider by name
func (k *Kattie) GetProvider(name string) (LLMProvider, bool) {
	return k.providerManager.GetProvider(name)
}

// ListProviders returns all registered provider names
func (k *Kattie) ListProviders() []string {
	return k.providerManager.ListProviders()
}

// Usage Tracking Methods

// GetSessionUsage returns usage statistics for a specific session
func (k *Kattie) GetSessionUsage(ctx context.Context, sessionID string) (*SessionUsage, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	return k.usageTracker.GetSessionUsage(ctx, sessionID)
}

// GetPeriodUsage returns usage statistics for a specific period
func (k *Kattie) GetPeriodUsage(ctx context.Context, periodType PeriodType, period string) (*PeriodUsage, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	return k.usageTracker.GetPeriodUsage(ctx, periodType, period)
}

// GetUsageSummary returns a comprehensive usage overview
func (k *Kattie) GetUsageSummary(ctx context.Context) (*UsageSummary, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	return k.usageTracker.GetUsageSummary(ctx)
}

// GetTodayUsage returns today's usage statistics
func (k *Kattie) GetTodayUsage(ctx context.Context) (*PeriodUsage, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	today := k.usageTracker.formatPeriod(time.Now(), PeriodTypeDaily)
	return k.usageTracker.GetPeriodUsage(ctx, PeriodTypeDaily, today)
}

// GetThisWeekUsage returns this week's usage statistics
func (k *Kattie) GetThisWeekUsage(ctx context.Context) (*PeriodUsage, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	thisWeek := k.usageTracker.formatPeriod(time.Now(), PeriodTypeWeekly)
	return k.usageTracker.GetPeriodUsage(ctx, PeriodTypeWeekly, thisWeek)
}

// GetThisMonthUsage returns this month's usage statistics
func (k *Kattie) GetThisMonthUsage(ctx context.Context) (*PeriodUsage, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	thisMonth := k.usageTracker.formatPeriod(time.Now(), PeriodTypeMonthly)
	return k.usageTracker.GetPeriodUsage(ctx, PeriodTypeMonthly, thisMonth)
}

// ExportUsageData exports usage data in JSON or CSV format
func (k *Kattie) ExportUsageData(ctx context.Context, format string, periodType PeriodType, startDate, endDate time.Time) ([]byte, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	return k.usageTracker.ExportUsageData(ctx, format, periodType, startDate, endDate)
}

// UpdateCostRates updates cost rates for providers
func (k *Kattie) UpdateCostRates(rates map[string]CostRate) error {
	if k.usageTracker == nil {
		return fmt.Errorf("usage tracking not enabled")
	}
	k.usageTracker.UpdateCostRates(rates)
	return nil
}

// GetCostRates returns current cost rates
func (k *Kattie) GetCostRates() (map[string]CostRate, error) {
	if k.usageTracker == nil {
		return nil, fmt.Errorf("usage tracking not enabled")
	}
	return k.usageTracker.GetCostRates(), nil
}

// IsUsageTrackingEnabled returns whether usage tracking is enabled
func (k *Kattie) IsUsageTrackingEnabled() bool {
	return k.usageTracker != nil
}

// Intent System Methods

// RegisterIntent registers a new intent for LLM tool calling
func (k *Kattie) RegisterIntent(intent Intent, options ...IntentOption) error {
	if k.intentManager == nil {
		return fmt.Errorf("intent system not enabled")
	}
	return k.intentManager.RegisterIntent(intent, options...)
}

// ListIntents returns all registered intent codes
func (k *Kattie) ListIntents() []string {
	if k.intentManager == nil {
		return []string{}
	}
	return k.intentManager.ListIntents()
}

// GetIntentMetadata returns metadata for a specific intent
func (k *Kattie) GetIntentMetadata(code string) (*IntentMetadata, bool) {
	if k.intentManager == nil {
		return nil, false
	}
	return k.intentManager.GetIntentMetadata(code)
}

// EnableIntent enables a specific intent
func (k *Kattie) EnableIntent(code string) error {
	if k.intentManager == nil {
		return fmt.Errorf("intent system not enabled")
	}
	return k.intentManager.EnableIntent(code)
}

// DisableIntent disables a specific intent
func (k *Kattie) DisableIntent(code string) error {
	if k.intentManager == nil {
		return fmt.Errorf("intent system not enabled")
	}
	return k.intentManager.DisableIntent(code)
}

// GetIntentStats returns statistics about intent usage
func (k *Kattie) GetIntentStats() map[string]IntentStats {
	if k.intentManager == nil {
		return map[string]IntentStats{}
	}
	return k.intentManager.GetIntentStats()
}

// GetIntentExecutionHistory returns recent intent executions
func (k *Kattie) GetIntentExecutionHistory(limit int) []*IntentExecution {
	if k.intentManager == nil {
		return []*IntentExecution{}
	}
	return k.intentManager.GetExecutionHistory(limit)
}

// IsIntentSystemEnabled returns whether intent system is enabled
func (k *Kattie) IsIntentSystemEnabled() bool {
	return k.intentManager != nil && k.intentManager.IsEnabled()
}

// GetIntentConfig returns the current intent configuration
func (k *Kattie) GetIntentConfig() IntentConfig {
	if k.intentManager == nil {
		return IntentConfig{}
	}
	return k.intentManager.GetConfig()
}

// UpdateIntentConfig updates the intent configuration
func (k *Kattie) UpdateIntentConfig(config IntentConfig) error {
	if k.intentManager == nil {
		return fmt.Errorf("intent system not enabled")
	}
	k.intentManager.UpdateConfig(config)
	return nil
}

// Middleware System Methods

// registerBuiltinMiddlewares registers the built-in middlewares based on configuration
func (k *Kattie) registerBuiltinMiddlewares() error {
	config := k.config.Middleware

	// Register timing middleware (highest priority)
	if config.EnableBuiltinTiming {
		timing := NewTimingMiddleware(k.logger)
		if err := k.middlewareManager.RegisterMiddleware(timing, MiddlewareConfig{
			Name:        "timing",
			Type:        MiddlewareTypeGlobal,
			Priority:    10,
			Description: "Measures execution time for performance monitoring",
			Author:      "Kattie SDK",
			Version:     "1.0.0",
			Tags:        []string{"builtin", "timing", "performance"},
		}); err != nil {
			return fmt.Errorf("failed to register timing middleware: %w", err)
		}
	}

	// Register logging middleware (high priority)
	if config.EnableBuiltinLogging {
		logging := NewLoggingMiddleware(k.logger, config.LogParameters, config.LogResponse)
		if err := k.middlewareManager.RegisterMiddleware(logging, MiddlewareConfig{
			Name:        "logging",
			Type:        MiddlewareTypeGlobal,
			Priority:    50,
			Description: "Logs request details and execution flow",
			Author:      "Kattie SDK",
			Version:     "1.0.0",
			Tags:        []string{"builtin", "logging", "observability"},
		}); err != nil {
			return fmt.Errorf("failed to register logging middleware: %w", err)
		}
	}

	// Register validation middleware (high priority)
	if config.EnableBuiltinValidation {
		validation := NewValidationMiddleware(k.logger)
		if err := k.middlewareManager.RegisterMiddleware(validation, MiddlewareConfig{
			Name:        "validation",
			Type:        MiddlewareTypeGlobal,
			Priority:    100,
			Description: "Validates intent parameters before execution",
			Author:      "Kattie SDK",
			Version:     "1.0.0",
			Tags:        []string{"builtin", "validation", "security"},
		}); err != nil {
			return fmt.Errorf("failed to register validation middleware: %w", err)
		}
	}

	// Register rate limiting middleware (medium priority)
	if config.EnableBuiltinRateLimit {
		rateLimit := NewRateLimitingMiddleware(k.logger, config.GlobalRateLimit)
		if err := k.middlewareManager.RegisterMiddleware(rateLimit, MiddlewareConfig{
			Name:        "rate_limiting",
			Type:        MiddlewareTypeGlobal,
			Priority:    150,
			Description: "Enforces rate limits to prevent abuse",
			Author:      "Kattie SDK",
			Version:     "1.0.0",
			Tags:        []string{"builtin", "rate_limiting", "security"},
		}); err != nil {
			return fmt.Errorf("failed to register rate limiting middleware: %w", err)
		}
	}

	// Register authentication middleware (medium priority)
	if config.EnableBuiltinAuth {
		auth := NewAuthenticationMiddleware(k.logger, config.RequireAuth)
		if err := k.middlewareManager.RegisterMiddleware(auth, MiddlewareConfig{
			Name:        "authentication",
			Type:        MiddlewareTypeGlobal,
			Priority:    200,
			Description: "Handles user authentication and authorization",
			Author:      "Kattie SDK",
			Version:     "1.0.0",
			Tags:        []string{"builtin", "authentication", "security"},
		}); err != nil {
			return fmt.Errorf("failed to register authentication middleware: %w", err)
		}
	}

	// Register permission middleware (after auth)
	permission := NewPermissionMiddleware(k.logger)
	if err := k.middlewareManager.RegisterMiddleware(permission, MiddlewareConfig{
		Name:        "permission",
		Type:        MiddlewareTypeGlobal,
		Priority:    250,
		Description: "Checks user permissions for intent execution",
		Author:      "Kattie SDK",
		Version:     "1.0.0",
		Tags:        []string{"builtin", "permission", "security"},
	}); err != nil {
		return fmt.Errorf("failed to register permission middleware: %w", err)
	}

	// Register security middleware if security system is enabled
	if k.securityManager != nil {
		securityMiddleware := NewSecurityMiddleware(k.securityManager, k.logger)
		if err := k.middlewareManager.RegisterMiddleware(securityMiddleware, MiddlewareConfig{
			Name:        "security",
			Type:        MiddlewareTypeGlobal,
			Priority:    75,
			Description: "Advanced security validation and threat detection",
			Author:      "Kattie SDK",
			Version:     "1.0.0",
			Tags:        []string{"builtin", "security", "threat_detection"},
		}); err != nil {
			return fmt.Errorf("failed to register security middleware: %w", err)
		}
	}

	// Register error handling middleware (lowest priority - runs last)
	errorHandling := NewErrorHandlingMiddleware(k.logger, config.ContinueOnError, config.MaxErrors)
	if err := k.middlewareManager.RegisterMiddleware(errorHandling, MiddlewareConfig{
		Name:        "error_handling",
		Type:        MiddlewareTypeGlobal,
		Priority:    1000,
		Description: "Handles and transforms errors for user-friendly responses",
		Author:      "Kattie SDK",
		Version:     "1.0.0",
		Tags:        []string{"builtin", "error_handling", "user_experience"},
	}); err != nil {
		return fmt.Errorf("failed to register error handling middleware: %w", err)
	}

	k.logger.Info("builtin middlewares registered successfully",
		zap.Int("count", len(k.middlewareManager.ListMiddlewares())))

	return nil
}

// RegisterMiddleware registers a custom middleware
func (k *Kattie) RegisterMiddleware(middleware Middleware, config MiddlewareConfig) error {
	if k.middlewareManager == nil {
		return fmt.Errorf("middleware system not enabled")
	}
	return k.middlewareManager.RegisterMiddleware(middleware, config)
}

// GetMiddleware returns a middleware by name
func (k *Kattie) GetMiddleware(name string) (Middleware, bool) {
	if k.middlewareManager == nil {
		return nil, false
	}
	return k.middlewareManager.GetMiddleware(name)
}

// ListMiddlewares returns all registered middleware names
func (k *Kattie) ListMiddlewares() []string {
	if k.middlewareManager == nil {
		return []string{}
	}
	return k.middlewareManager.ListMiddlewares()
}

// EnableMiddleware enables a middleware
func (k *Kattie) EnableMiddleware(name string) error {
	if k.middlewareManager == nil {
		return fmt.Errorf("middleware system not enabled")
	}
	return k.middlewareManager.EnableMiddleware(name)
}

// DisableMiddleware disables a middleware
func (k *Kattie) DisableMiddleware(name string) error {
	if k.middlewareManager == nil {
		return fmt.Errorf("middleware system not enabled")
	}
	return k.middlewareManager.DisableMiddleware(name)
}

// GetMiddlewareStats returns middleware execution statistics
func (k *Kattie) GetMiddlewareStats() map[string]MiddlewareStats {
	if k.middlewareManager == nil {
		return map[string]MiddlewareStats{}
	}
	return k.middlewareManager.GetMiddlewareStats()
}

// IsMiddlewareSystemEnabled returns whether middleware system is enabled
func (k *Kattie) IsMiddlewareSystemEnabled() bool {
	return k.middlewareManager != nil
}

// GetMiddlewareConfig returns the current middleware configuration
func (k *Kattie) GetMiddlewareConfig() MiddlewareSystemConfig {
	return k.config.Middleware
}

// SetIntentPermissions sets required permissions for an intent (convenience method)
func (k *Kattie) SetIntentPermissions(intentCode string, permissions []string) error {
	if k.middlewareManager == nil {
		return fmt.Errorf("middleware system not enabled")
	}

	permissionMiddleware, exists := k.middlewareManager.GetMiddleware("permission")
	if !exists {
		return fmt.Errorf("permission middleware not found")
	}

	if pm, ok := permissionMiddleware.(*PermissionMiddleware); ok {
		pm.SetIntentPermissions(intentCode, permissions)
		return nil
	}

	return fmt.Errorf("permission middleware type assertion failed")
}

// SetIntentRateLimit sets rate limit for a specific intent (convenience method)
func (k *Kattie) SetIntentRateLimit(intentCode string, limit RateLimit) error {
	if k.middlewareManager == nil {
		return fmt.Errorf("middleware system not enabled")
	}

	rateLimitMiddleware, exists := k.middlewareManager.GetMiddleware("rate_limiting")
	if !exists {
		return fmt.Errorf("rate limiting middleware not found")
	}

	if rlm, ok := rateLimitMiddleware.(*RateLimitingMiddleware); ok {
		rlm.SetIntentRateLimit(intentCode, limit)
		return nil
	}

	return fmt.Errorf("rate limiting middleware type assertion failed")
}

// Security System Methods

// GetSecurityStats returns security system statistics
func (k *Kattie) GetSecurityStats() SecurityStats {
	if k.securityManager == nil {
		return SecurityStats{}
	}
	return k.securityManager.GetSecurityStats()
}

// BlockIP manually blocks an IP address
func (k *Kattie) BlockIP(ip, reason string) error {
	if k.securityManager == nil {
		return fmt.Errorf("security system not enabled")
	}
	k.securityManager.blockIP(ip, reason, []SecurityViolation{})
	return nil
}

// UnblockIP removes an IP from the block list
func (k *Kattie) UnblockIP(ip string) error {
	if k.securityManager == nil {
		return fmt.Errorf("security system not enabled")
	}
	k.securityManager.removeIPBlockFromRedis(ip)
	delete(k.securityManager.blockedIPs, ip)
	return nil
}

// IsIPBlocked checks if an IP is currently blocked
func (k *Kattie) IsIPBlocked(ip string) bool {
	if k.securityManager == nil {
		return false
	}
	return k.securityManager.isIPBlocked(ip)
}

// GetIPReputation gets the reputation score for an IP
func (k *Kattie) GetIPReputation(ip string) float64 {
	if k.securityManager == nil || k.securityManager.ipReputation == nil {
		return 0.5 // Neutral
	}
	return k.securityManager.ipReputation.GetReputationScore(ip)
}

// AddIPToWhitelist adds an IP to the security whitelist
func (k *Kattie) AddIPToWhitelist(ip string) error {
	if k.securityManager == nil {
		return fmt.Errorf("security system not enabled")
	}

	// Add to current whitelist
	k.securityManager.config.WhitelistedIPs = append(k.securityManager.config.WhitelistedIPs, ip)

	k.logger.Info("IP added to whitelist", zap.String("ip", ip))
	return nil
}

// RemoveIPFromWhitelist removes an IP from the security whitelist
func (k *Kattie) RemoveIPFromWhitelist(ip string) error {
	if k.securityManager == nil {
		return fmt.Errorf("security system not enabled")
	}

	// Remove from whitelist
	whitelist := k.securityManager.config.WhitelistedIPs
	for i, whiteIP := range whitelist {
		if whiteIP == ip {
			k.securityManager.config.WhitelistedIPs = append(whitelist[:i], whitelist[i+1:]...)
			break
		}
	}

	k.logger.Info("IP removed from whitelist", zap.String("ip", ip))
	return nil
}

// AnalyzeContent performs spam analysis on content
func (k *Kattie) AnalyzeContent(content, userID string) (float64, error) {
	if k.securityManager == nil || k.securityManager.spamDetector == nil {
		return 0.0, fmt.Errorf("security system or spam detector not enabled")
	}

	ctx := context.Background()
	return k.securityManager.spamDetector.AnalyzeContent(ctx, content, userID)
}

// IsSecuritySystemEnabled returns whether security system is enabled
func (k *Kattie) IsSecuritySystemEnabled() bool {
	return k.securityManager != nil
}

// GetSecurityConfig returns the current security configuration
func (k *Kattie) GetSecurityConfig() SecurityConfig {
	if k.securityManager == nil {
		return SecurityConfig{}
	}
	return k.securityManager.config
}

// UpdateSecurityConfig updates security configuration
func (k *Kattie) UpdateSecurityConfig(config SecurityConfig) error {
	if k.securityManager == nil {
		return fmt.Errorf("security system not enabled")
	}

	k.securityManager.config = config
	k.logger.Info("security configuration updated",
		zap.Bool("enabled", config.Enabled),
		zap.Bool("ip_blocking", config.EnableIPBlocking),
		zap.Bool("spam_detection", config.EnableSpamDetection))

	return nil
}

// Debug System Methods

// StartDebugUI starts the debug web UI system
func (k *Kattie) StartDebugUI() error {
	if k.debugManager == nil {
		return fmt.Errorf("debug system not enabled")
	}
	return k.debugManager.Start()
}

// StopDebugUI stops the debug web UI system
func (k *Kattie) StopDebugUI() error {
	if k.debugManager == nil {
		return fmt.Errorf("debug system not enabled")
	}
	return k.debugManager.Stop()
}

// IsDebugUIRunning returns whether debug UI is running
func (k *Kattie) IsDebugUIRunning() bool {
	if k.debugManager == nil {
		return false
	}
	return k.debugManager.IsRunning()
}

// GetDebugURL returns the debug UI URL
func (k *Kattie) GetDebugURL() string {
	if k.debugManager == nil {
		return ""
	}
	return fmt.Sprintf("http://%s:%d", k.config.Debug.WebHost, k.config.Debug.WebPort)
}

// GetDebugMetrics returns current debug metrics
func (k *Kattie) GetDebugMetrics() DebugMetrics {
	if k.debugManager == nil {
		return DebugMetrics{}
	}
	return k.debugManager.GetMetrics()
}

// GetDebugEvents returns recent debug events
func (k *Kattie) GetDebugEvents(limit int) []DebugEvent {
	if k.debugManager == nil {
		return []DebugEvent{}
	}
	return k.debugManager.GetRecentEvents(limit)
}

// LogDebugEvent logs a custom debug event
func (k *Kattie) LogDebugEvent(eventType, category, message string, data map[string]interface{}) {
	if k.debugManager == nil {
		return
	}

	event := DebugEvent{
		Type:     eventType,
		Category: category,
		Message:  message,
		Success:  true,
		Data:     data,
		Tags:     []string{"custom"},
	}

	k.debugManager.LogEvent(event)
}

// IsDebugSystemEnabled returns whether debug system is enabled
func (k *Kattie) IsDebugSystemEnabled() bool {
	return k.debugManager != nil
}

// GetDebugConfig returns the current debug configuration
func (k *Kattie) GetDebugConfig() DebugConfig {
	if k.debugManager == nil {
		return DebugConfig{}
	}
	return k.debugManager.GetConfig()
}
