package kattie

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/wirnat/kattie/types"
	"go.uber.org/zap"
)

// Middleware defines the interface that all middleware must implement
type Middleware interface {
	// Name returns the unique name of this middleware
	Name() string

	// Priority returns the execution priority (lower number = higher priority)
	Priority() int

	// Process processes the middleware logic
	// Returns nil to continue to next middleware, or error to stop the chain
	Process(ctx *MiddlewareContext) error
}

// MiddlewareContext holds the context and data passed through the middleware chain
type MiddlewareContext struct {
	// Core context
	Context   context.Context
	SessionID string
	UserID    string

	// Intent information
	IntentCode string
	ToolCall   *types.ToolCall
	Intent     Intent
	Parameters map[string]interface{}

	// Request metadata
	RequestID string
	Timestamp time.Time
	ClientIP  string
	UserAgent string

	// Processing state
	Data     map[string]interface{} // Shared data between middlewares
	Metadata map[string]interface{} // Request metadata
	Errors   []error                // Collected errors
	Warnings []string               // Warning messages

	// Rate limiting context
	RateLimitKey string
	RateLimitTTL time.Duration

	// Authentication context
	AuthToken   string
	AuthUser    interface{}
	Permissions []string

	// Processing metrics
	StartTime       time.Time
	MiddlewareTimes map[string]time.Duration

	// Control flags
	SkipRemaining  bool // If true, skip remaining middlewares but continue execution
	AbortExecution bool // If true, abort the entire execution

	// Response modification
	ModifyResponse bool
	ResponseData   interface{}
	ResponseError  error
}

// NewMiddlewareContext creates a new middleware context
func NewMiddlewareContext(ctx context.Context, sessionID, intentCode string, toolCall *types.ToolCall) *MiddlewareContext {
	return &MiddlewareContext{
		Context:         ctx,
		SessionID:       sessionID,
		IntentCode:      intentCode,
		ToolCall:        toolCall,
		RequestID:       fmt.Sprintf("req_%d", time.Now().UnixNano()),
		Timestamp:       time.Now(),
		Data:            make(map[string]interface{}),
		Metadata:        make(map[string]interface{}),
		Errors:          make([]error, 0),
		Warnings:        make([]string, 0),
		Permissions:     make([]string, 0),
		MiddlewareTimes: make(map[string]time.Duration),
		StartTime:       time.Now(),
	}
}

// AddError adds an error to the context
func (mc *MiddlewareContext) AddError(err error) {
	if err != nil {
		mc.Errors = append(mc.Errors, err)
	}
}

// AddWarning adds a warning message to the context
func (mc *MiddlewareContext) AddWarning(message string) {
	mc.Warnings = append(mc.Warnings, message)
}

// HasErrors returns true if there are any errors
func (mc *MiddlewareContext) HasErrors() bool {
	return len(mc.Errors) > 0
}

// GetFirstError returns the first error if any
func (mc *MiddlewareContext) GetFirstError() error {
	if len(mc.Errors) > 0 {
		return mc.Errors[0]
	}
	return nil
}

// SetData sets a value in the shared data map
func (mc *MiddlewareContext) SetData(key string, value interface{}) {
	mc.Data[key] = value
}

// GetData gets a value from the shared data map
func (mc *MiddlewareContext) GetData(key string) (interface{}, bool) {
	value, exists := mc.Data[key]
	return value, exists
}

// SetMetadata sets metadata for the request
func (mc *MiddlewareContext) SetMetadata(key string, value interface{}) {
	mc.Metadata[key] = value
}

// GetMetadata gets metadata from the request
func (mc *MiddlewareContext) GetMetadata(key string) (interface{}, bool) {
	value, exists := mc.Metadata[key]
	return value, exists
}

// HasPermission checks if the user has a specific permission
func (mc *MiddlewareContext) HasPermission(permission string) bool {
	for _, p := range mc.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// AddPermission adds a permission to the user context
func (mc *MiddlewareContext) AddPermission(permission string) {
	if !mc.HasPermission(permission) {
		mc.Permissions = append(mc.Permissions, permission)
	}
}

// GetTotalProcessingTime returns the total time spent in middleware processing
func (mc *MiddlewareContext) GetTotalProcessingTime() time.Duration {
	return time.Since(mc.StartTime)
}

// MiddlewareType defines the type of middleware
type MiddlewareType string

const (
	MiddlewareTypeGlobal         MiddlewareType = "global"          // Applied to all intents
	MiddlewareTypeIntentSpecific MiddlewareType = "intent_specific" // Applied to specific intents
	MiddlewareTypeConditional    MiddlewareType = "conditional"     // Applied based on conditions
)

// MiddlewareConfig holds configuration for a middleware
type MiddlewareConfig struct {
	Name        string                 `json:"name"`
	Type        MiddlewareType         `json:"type"`
	Priority    int                    `json:"priority"`
	Enabled     bool                   `json:"enabled"`
	IntentCodes []string               `json:"intent_codes,omitempty"` // For intent-specific middleware
	Conditions  map[string]interface{} `json:"conditions,omitempty"`   // For conditional middleware
	Config      map[string]interface{} `json:"config,omitempty"`       // Middleware-specific config
	Description string                 `json:"description,omitempty"`
	Author      string                 `json:"author,omitempty"`
	Version     string                 `json:"version,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
}

// MiddlewareManager manages the middleware chain and execution
type MiddlewareManager struct {
	middlewares      map[string]Middleware       // name -> middleware
	configs          map[string]MiddlewareConfig // name -> config
	globalChain      []string                    // ordered list of global middleware names
	intentChains     map[string][]string         // intent_code -> ordered middleware names
	conditionalChain []string                    // ordered list of conditional middleware names
	mu               sync.RWMutex
	logger           *zap.Logger
}

// NewMiddlewareManager creates a new middleware manager
func NewMiddlewareManager(logger *zap.Logger) *MiddlewareManager {
	return &MiddlewareManager{
		middlewares:      make(map[string]Middleware),
		configs:          make(map[string]MiddlewareConfig),
		globalChain:      make([]string, 0),
		intentChains:     make(map[string][]string),
		conditionalChain: make([]string, 0),
		logger:           logger,
	}
}

// RegisterMiddleware registers a new middleware
func (mm *MiddlewareManager) RegisterMiddleware(middleware Middleware, config MiddlewareConfig) error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	name := middleware.Name()
	if name == "" {
		return fmt.Errorf("middleware name cannot be empty")
	}

	// Check for duplicate registration
	if _, exists := mm.middlewares[name]; exists {
		return fmt.Errorf("middleware '%s' already registered", name)
	}

	// Set default values
	if config.Name == "" {
		config.Name = name
	}
	if config.Priority == 0 {
		config.Priority = middleware.Priority()
	}
	if config.Type == "" {
		config.Type = MiddlewareTypeGlobal
	}
	config.Enabled = true // Enable by default

	// Store middleware and config
	mm.middlewares[name] = middleware
	mm.configs[name] = config

	// Add to appropriate chain based on type
	switch config.Type {
	case MiddlewareTypeGlobal:
		mm.addToGlobalChain(name)
	case MiddlewareTypeIntentSpecific:
		for _, intentCode := range config.IntentCodes {
			mm.addToIntentChain(intentCode, name)
		}
	case MiddlewareTypeConditional:
		mm.addToConditionalChain(name)
	}

	mm.logger.Info("middleware registered",
		zap.String("name", name),
		zap.String("type", string(config.Type)),
		zap.Int("priority", config.Priority))

	return nil
}

// addToGlobalChain adds middleware to global chain and sorts by priority
func (mm *MiddlewareManager) addToGlobalChain(name string) {
	mm.globalChain = append(mm.globalChain, name)
	mm.sortChain(mm.globalChain)
}

// addToIntentChain adds middleware to intent-specific chain and sorts by priority
func (mm *MiddlewareManager) addToIntentChain(intentCode, name string) {
	if mm.intentChains[intentCode] == nil {
		mm.intentChains[intentCode] = make([]string, 0)
	}
	mm.intentChains[intentCode] = append(mm.intentChains[intentCode], name)
	mm.sortChain(mm.intentChains[intentCode])
}

// addToConditionalChain adds middleware to conditional chain and sorts by priority
func (mm *MiddlewareManager) addToConditionalChain(name string) {
	mm.conditionalChain = append(mm.conditionalChain, name)
	mm.sortChain(mm.conditionalChain)
}

// sortChain sorts a middleware chain by priority (lower number = higher priority)
func (mm *MiddlewareManager) sortChain(chain []string) {
	sort.Slice(chain, func(i, j int) bool {
		priI := mm.configs[chain[i]].Priority
		priJ := mm.configs[chain[j]].Priority
		return priI < priJ
	})
}

// ExecuteMiddlewareChain executes the middleware chain for a given intent
func (mm *MiddlewareManager) ExecuteMiddlewareChain(ctx *MiddlewareContext) error {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	if ctx == nil {
		return fmt.Errorf("middleware context cannot be nil")
	}

	// Build the complete middleware chain for this intent
	chain := mm.buildMiddlewareChain(ctx.IntentCode, ctx)

	mm.logger.Debug("executing middleware chain",
		zap.String("intent", ctx.IntentCode),
		zap.String("request_id", ctx.RequestID),
		zap.Int("middleware_count", len(chain)))

	// Execute each middleware in the chain
	for _, middlewareName := range chain {
		if ctx.SkipRemaining {
			mm.logger.Debug("skipping remaining middlewares",
				zap.String("middleware", middlewareName),
				zap.String("request_id", ctx.RequestID))
			break
		}

		if ctx.AbortExecution {
			return fmt.Errorf("execution aborted by middleware")
		}

		middleware, exists := mm.middlewares[middlewareName]
		if !exists {
			mm.logger.Warn("middleware not found", zap.String("name", middlewareName))
			continue
		}

		config := mm.configs[middlewareName]
		if !config.Enabled {
			mm.logger.Debug("middleware disabled, skipping", zap.String("name", middlewareName))
			continue
		}

		// Execute middleware with timing
		startTime := time.Now()
		err := middleware.Process(ctx)
		executionTime := time.Since(startTime)

		// Record execution time
		ctx.MiddlewareTimes[middlewareName] = executionTime

		if err != nil {
			mm.logger.Error("middleware execution failed",
				zap.String("middleware", middlewareName),
				zap.String("intent", ctx.IntentCode),
				zap.Error(err),
				zap.Duration("execution_time", executionTime))

			ctx.AddError(fmt.Errorf("middleware '%s' failed: %w", middlewareName, err))
			return err
		}

		mm.logger.Debug("middleware executed successfully",
			zap.String("middleware", middlewareName),
			zap.Duration("execution_time", executionTime))
	}

	// Log final execution summary
	totalTime := ctx.GetTotalProcessingTime()
	mm.logger.Info("middleware chain completed",
		zap.String("intent", ctx.IntentCode),
		zap.String("request_id", ctx.RequestID),
		zap.Duration("total_time", totalTime),
		zap.Int("errors", len(ctx.Errors)),
		zap.Int("warnings", len(ctx.Warnings)))

	return nil
}

// buildMiddlewareChain builds the complete middleware chain for an intent
func (mm *MiddlewareManager) buildMiddlewareChain(intentCode string, ctx *MiddlewareContext) []string {
	chain := make([]string, 0)

	// Add global middlewares
	chain = append(chain, mm.globalChain...)

	// Add intent-specific middlewares
	if intentChain, exists := mm.intentChains[intentCode]; exists {
		chain = append(chain, intentChain...)
	}

	// Add conditional middlewares (if conditions are met)
	for _, middlewareName := range mm.conditionalChain {
		config := mm.configs[middlewareName]
		if mm.evaluateConditions(config.Conditions, ctx) {
			chain = append(chain, middlewareName)
		}
	}

	// Remove duplicates while preserving priority order
	return mm.removeDuplicates(chain)
}

// evaluateConditions evaluates middleware conditions
func (mm *MiddlewareManager) evaluateConditions(conditions map[string]interface{}, ctx *MiddlewareContext) bool {
	if len(conditions) == 0 {
		return true // No conditions means always execute
	}

	// Simple condition evaluation - can be extended
	for key, value := range conditions {
		switch key {
		case "user_id":
			if ctx.UserID != fmt.Sprintf("%v", value) {
				return false
			}
		case "session_id":
			if ctx.SessionID != fmt.Sprintf("%v", value) {
				return false
			}
		case "intent_code":
			if ctx.IntentCode != fmt.Sprintf("%v", value) {
				return false
			}
		case "has_permission":
			if !ctx.HasPermission(fmt.Sprintf("%v", value)) {
				return false
			}
			// Add more condition types as needed
		}
	}

	return true
}

// removeDuplicates removes duplicate middleware names while preserving order
func (mm *MiddlewareManager) removeDuplicates(chain []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0)

	for _, name := range chain {
		if !seen[name] {
			seen[name] = true
			result = append(result, name)
		}
	}

	return result
}

// GetMiddleware returns a middleware by name
func (mm *MiddlewareManager) GetMiddleware(name string) (Middleware, bool) {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	middleware, exists := mm.middlewares[name]
	return middleware, exists
}

// GetMiddlewareConfig returns middleware configuration by name
func (mm *MiddlewareManager) GetMiddlewareConfig(name string) (MiddlewareConfig, bool) {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	config, exists := mm.configs[name]
	return config, exists
}

// ListMiddlewares returns all registered middleware names
func (mm *MiddlewareManager) ListMiddlewares() []string {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	names := make([]string, 0, len(mm.middlewares))
	for name := range mm.middlewares {
		names = append(names, name)
	}
	return names
}

// EnableMiddleware enables a middleware
func (mm *MiddlewareManager) EnableMiddleware(name string) error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	config, exists := mm.configs[name]
	if !exists {
		return fmt.Errorf("middleware '%s' not found", name)
	}

	config.Enabled = true
	mm.configs[name] = config

	mm.logger.Info("middleware enabled", zap.String("name", name))
	return nil
}

// DisableMiddleware disables a middleware
func (mm *MiddlewareManager) DisableMiddleware(name string) error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	config, exists := mm.configs[name]
	if !exists {
		return fmt.Errorf("middleware '%s' not found", name)
	}

	config.Enabled = false
	mm.configs[name] = config

	mm.logger.Info("middleware disabled", zap.String("name", name))
	return nil
}

// GetMiddlewareStats returns statistics about middleware execution
func (mm *MiddlewareManager) GetMiddlewareStats() map[string]MiddlewareStats {
	// This would typically be stored in Redis or memory for production
	// For now, return empty stats as placeholder
	return make(map[string]MiddlewareStats)
}

// MiddlewareStats holds statistics about middleware execution
type MiddlewareStats struct {
	Name            string        `json:"name"`
	TotalExecutions int           `json:"total_executions"`
	SuccessCount    int           `json:"success_count"`
	ErrorCount      int           `json:"error_count"`
	AverageTime     time.Duration `json:"average_time"`
	MaxTime         time.Duration `json:"max_time"`
	MinTime         time.Duration `json:"min_time"`
	LastExecution   time.Time     `json:"last_execution"`
}
