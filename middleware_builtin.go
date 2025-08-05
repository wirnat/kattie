package kattie

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
)

// ValidationMiddleware performs parameter validation
type ValidationMiddleware struct {
	logger *zap.Logger
}

// NewValidationMiddleware creates a new validation middleware
func NewValidationMiddleware(logger *zap.Logger) *ValidationMiddleware {
	return &ValidationMiddleware{logger: logger}
}

func (v *ValidationMiddleware) Name() string {
	return "validation"
}

func (v *ValidationMiddleware) Priority() int {
	return 100 // High priority - validate early
}

func (v *ValidationMiddleware) Process(ctx *MiddlewareContext) error {
	if ctx.Intent == nil {
		return fmt.Errorf("intent not available for validation")
	}

	// Validate parameters using existing validation logic
	if err := ValidateParameters(ctx.Intent, ctx.Parameters); err != nil {
		v.logger.Warn("parameter validation failed",
			zap.String("intent", ctx.IntentCode),
			zap.Error(err))
		ctx.AddError(fmt.Errorf("validation failed: %w", err))
		ctx.AbortExecution = true
		return err
	}

	ctx.SetMetadata("validation_passed", true)
	ctx.SetMetadata("validation_time", time.Now())

	v.logger.Debug("parameter validation passed",
		zap.String("intent", ctx.IntentCode),
		zap.String("request_id", ctx.RequestID))

	return nil
}

// AuthenticationMiddleware performs authentication checks
type AuthenticationMiddleware struct {
	logger       *zap.Logger
	requiredAuth bool
	validTokens  map[string]string // token -> user_id (for demo)
	adminTokens  map[string]bool   // token -> is_admin
}

// NewAuthenticationMiddleware creates a new authentication middleware
func NewAuthenticationMiddleware(logger *zap.Logger, requiredAuth bool) *AuthenticationMiddleware {
	return &AuthenticationMiddleware{
		logger:       logger,
		requiredAuth: requiredAuth,
		validTokens: map[string]string{
			"demo_token_123":  "user_123",
			"admin_token_456": "admin_456",
			"test_token_789":  "test_789",
		},
		adminTokens: map[string]bool{
			"admin_token_456": true,
		},
	}
}

func (a *AuthenticationMiddleware) Name() string {
	return "authentication"
}

func (a *AuthenticationMiddleware) Priority() int {
	return 200 // Run after validation but before business logic
}

func (a *AuthenticationMiddleware) Process(ctx *MiddlewareContext) error {
	// Skip authentication if not required
	if !a.requiredAuth {
		ctx.SetMetadata("auth_required", false)
		return nil
	}

	// Extract auth token from context or metadata
	token := ctx.AuthToken
	if token == "" {
		// Try to get from metadata
		if tokenVal, exists := ctx.GetMetadata("auth_token"); exists {
			if tokenStr, ok := tokenVal.(string); ok {
				token = tokenStr
			}
		}
	}

	if token == "" {
		err := fmt.Errorf("authentication token required")
		ctx.AddError(err)
		ctx.AbortExecution = true
		a.logger.Warn("authentication failed - no token",
			zap.String("intent", ctx.IntentCode),
			zap.String("request_id", ctx.RequestID))
		return err
	}

	// Validate token
	userID, isValid := a.validTokens[token]
	if !isValid {
		err := fmt.Errorf("invalid authentication token")
		ctx.AddError(err)
		ctx.AbortExecution = true
		a.logger.Warn("authentication failed - invalid token",
			zap.String("token", token[:8]+"..."),
			zap.String("request_id", ctx.RequestID))
		return err
	}

	// Set user context
	ctx.UserID = userID
	ctx.AuthUser = map[string]interface{}{
		"user_id": userID,
		"token":   token,
	}

	// Set permissions
	ctx.AddPermission("basic_access")
	if a.adminTokens[token] {
		ctx.AddPermission("admin_access")
		ctx.AddPermission("sensitive_operations")
	}

	ctx.SetMetadata("auth_success", true)
	ctx.SetMetadata("user_id", userID)
	ctx.SetMetadata("is_admin", a.adminTokens[token])

	a.logger.Debug("authentication successful",
		zap.String("user_id", userID),
		zap.String("intent", ctx.IntentCode),
		zap.Int("permissions", len(ctx.Permissions)))

	return nil
}

// LoggingMiddleware logs request details
type LoggingMiddleware struct {
	logger        *zap.Logger
	logParameters bool
	logResponse   bool
}

// NewLoggingMiddleware creates a new logging middleware
func NewLoggingMiddleware(logger *zap.Logger, logParameters, logResponse bool) *LoggingMiddleware {
	return &LoggingMiddleware{
		logger:        logger,
		logParameters: logParameters,
		logResponse:   logResponse,
	}
}

func (l *LoggingMiddleware) Name() string {
	return "logging"
}

func (l *LoggingMiddleware) Priority() int {
	return 50 // Log early in the chain
}

func (l *LoggingMiddleware) Process(ctx *MiddlewareContext) error {
	fields := []zap.Field{
		zap.String("intent", ctx.IntentCode),
		zap.String("request_id", ctx.RequestID),
		zap.String("session_id", ctx.SessionID),
		zap.String("user_id", ctx.UserID),
		zap.Time("timestamp", ctx.Timestamp),
	}

	if ctx.ClientIP != "" {
		fields = append(fields, zap.String("client_ip", ctx.ClientIP))
	}

	if ctx.UserAgent != "" {
		fields = append(fields, zap.String("user_agent", ctx.UserAgent))
	}

	if l.logParameters && len(ctx.Parameters) > 0 {
		// Sanitize sensitive parameters
		sanitizedParams := l.sanitizeParameters(ctx.Parameters)
		if paramJSON, err := json.Marshal(sanitizedParams); err == nil {
			fields = append(fields, zap.String("parameters", string(paramJSON)))
		}
	}

	l.logger.Info("intent execution started", fields...)

	// Store logging metadata
	ctx.SetMetadata("logged", true)
	ctx.SetMetadata("log_time", time.Now())

	return nil
}

// sanitizeParameters removes sensitive information from parameters
func (l *LoggingMiddleware) sanitizeParameters(params map[string]interface{}) map[string]interface{} {
	sanitized := make(map[string]interface{})
	sensitiveKeys := []string{"password", "token", "secret", "key", "auth", "credential"}

	for key, value := range params {
		keyLower := strings.ToLower(key)
		isSensitive := false

		for _, sensitive := range sensitiveKeys {
			if strings.Contains(keyLower, sensitive) {
				isSensitive = true
				break
			}
		}

		if isSensitive {
			sanitized[key] = "[REDACTED]"
		} else {
			sanitized[key] = value
		}
	}

	return sanitized
}

// RateLimitingMiddleware implements rate limiting
type RateLimitingMiddleware struct {
	logger      *zap.Logger
	limits      map[string]RateLimit   // intent_code -> rate limit
	globalLimit RateLimit              // global rate limit
	storage     map[string][]time.Time // key -> timestamps (in-memory for demo)
}

// RateLimit defines rate limiting configuration
type RateLimit struct {
	Requests int           // Number of requests
	Window   time.Duration // Time window
	Enabled  bool          // Whether rate limiting is enabled
}

// NewRateLimitingMiddleware creates a new rate limiting middleware
func NewRateLimitingMiddleware(logger *zap.Logger, globalLimit RateLimit) *RateLimitingMiddleware {
	return &RateLimitingMiddleware{
		logger:      logger,
		limits:      make(map[string]RateLimit),
		globalLimit: globalLimit,
		storage:     make(map[string][]time.Time),
	}
}

func (r *RateLimitingMiddleware) Name() string {
	return "rate_limiting"
}

func (r *RateLimitingMiddleware) Priority() int {
	return 150 // Run after auth but before main processing
}

func (r *RateLimitingMiddleware) Process(ctx *MiddlewareContext) error {
	// Check global rate limit
	if r.globalLimit.Enabled {
		key := fmt.Sprintf("global:%s", ctx.UserID)
		if r.isRateLimited(key, r.globalLimit) {
			err := fmt.Errorf("global rate limit exceeded")
			ctx.AddError(err)
			ctx.AbortExecution = true
			r.logger.Warn("global rate limit exceeded",
				zap.String("user_id", ctx.UserID),
				zap.String("key", key))
			return err
		}
	}

	// Check intent-specific rate limit
	if limit, exists := r.limits[ctx.IntentCode]; exists && limit.Enabled {
		key := fmt.Sprintf("intent:%s:%s", ctx.IntentCode, ctx.UserID)
		if r.isRateLimited(key, limit) {
			err := fmt.Errorf("intent rate limit exceeded for %s", ctx.IntentCode)
			ctx.AddError(err)
			ctx.AbortExecution = true
			r.logger.Warn("intent rate limit exceeded",
				zap.String("intent", ctx.IntentCode),
				zap.String("user_id", ctx.UserID))
			return err
		}
	}

	ctx.SetMetadata("rate_limit_checked", true)
	return nil
}

// isRateLimited checks if a key is rate limited
func (r *RateLimitingMiddleware) isRateLimited(key string, limit RateLimit) bool {
	now := time.Now()
	cutoff := now.Add(-limit.Window)

	// Get existing timestamps
	timestamps := r.storage[key]
	if timestamps == nil {
		timestamps = make([]time.Time, 0)
	}

	// Remove old timestamps
	validTimestamps := make([]time.Time, 0)
	for _, ts := range timestamps {
		if ts.After(cutoff) {
			validTimestamps = append(validTimestamps, ts)
		}
	}

	// Check if we're over the limit
	if len(validTimestamps) >= limit.Requests {
		return true
	}

	// Add current timestamp
	validTimestamps = append(validTimestamps, now)
	r.storage[key] = validTimestamps

	return false
}

// SetIntentRateLimit sets rate limit for a specific intent
func (r *RateLimitingMiddleware) SetIntentRateLimit(intentCode string, limit RateLimit) {
	r.limits[intentCode] = limit
}

// PermissionMiddleware checks user permissions
type PermissionMiddleware struct {
	logger              *zap.Logger
	requiredPermissions map[string][]string // intent_code -> required permissions
}

// NewPermissionMiddleware creates a new permission middleware
func NewPermissionMiddleware(logger *zap.Logger) *PermissionMiddleware {
	return &PermissionMiddleware{
		logger:              logger,
		requiredPermissions: make(map[string][]string),
	}
}

func (p *PermissionMiddleware) Name() string {
	return "permission"
}

func (p *PermissionMiddleware) Priority() int {
	return 250 // Run after authentication
}

func (p *PermissionMiddleware) Process(ctx *MiddlewareContext) error {
	requiredPerms, exists := p.requiredPermissions[ctx.IntentCode]
	if !exists || len(requiredPerms) == 0 {
		// No specific permissions required
		ctx.SetMetadata("permission_required", false)
		return nil
	}

	// Check if user has required permissions
	for _, requiredPerm := range requiredPerms {
		if !ctx.HasPermission(requiredPerm) {
			err := fmt.Errorf("insufficient permissions: requires %s", requiredPerm)
			ctx.AddError(err)
			ctx.AbortExecution = true
			p.logger.Warn("permission denied",
				zap.String("intent", ctx.IntentCode),
				zap.String("user_id", ctx.UserID),
				zap.String("required_permission", requiredPerm),
				zap.Strings("user_permissions", ctx.Permissions))
			return err
		}
	}

	ctx.SetMetadata("permission_granted", true)
	ctx.SetMetadata("checked_permissions", requiredPerms)

	p.logger.Debug("permission check passed",
		zap.String("intent", ctx.IntentCode),
		zap.String("user_id", ctx.UserID),
		zap.Strings("required_permissions", requiredPerms))

	return nil
}

// SetIntentPermissions sets required permissions for an intent
func (p *PermissionMiddleware) SetIntentPermissions(intentCode string, permissions []string) {
	p.requiredPermissions[intentCode] = permissions
}

// TimingMiddleware measures execution time
type TimingMiddleware struct {
	logger *zap.Logger
}

// NewTimingMiddleware creates a new timing middleware
func NewTimingMiddleware(logger *zap.Logger) *TimingMiddleware {
	return &TimingMiddleware{logger: logger}
}

func (t *TimingMiddleware) Name() string {
	return "timing"
}

func (t *TimingMiddleware) Priority() int {
	return 10 // Very high priority - measure from start
}

func (t *TimingMiddleware) Process(ctx *MiddlewareContext) error {
	// Set start time if not already set
	if ctx.StartTime.IsZero() {
		ctx.StartTime = time.Now()
	}

	ctx.SetMetadata("timing_start", ctx.StartTime)
	ctx.SetData("middleware_start_time", time.Now())

	t.logger.Debug("timing middleware executed",
		zap.String("intent", ctx.IntentCode),
		zap.String("request_id", ctx.RequestID),
		zap.Time("start_time", ctx.StartTime))

	return nil
}

// ErrorHandlingMiddleware handles and processes errors
type ErrorHandlingMiddleware struct {
	logger          *zap.Logger
	continueOnError bool
	maxErrors       int
	errorTransforms map[string]string // error pattern -> user message
}

// NewErrorHandlingMiddleware creates a new error handling middleware
func NewErrorHandlingMiddleware(logger *zap.Logger, continueOnError bool, maxErrors int) *ErrorHandlingMiddleware {
	return &ErrorHandlingMiddleware{
		logger:          logger,
		continueOnError: continueOnError,
		maxErrors:       maxErrors,
		errorTransforms: map[string]string{
			"validation failed": "Please check your input parameters",
			"authentication":    "Please check your authentication credentials",
			"permission":        "You don't have permission to perform this action",
			"rate limit":        "You're making requests too quickly. Please try again later",
		},
	}
}

func (e *ErrorHandlingMiddleware) Name() string {
	return "error_handling"
}

func (e *ErrorHandlingMiddleware) Priority() int {
	return 1000 // Very low priority - run last
}

func (e *ErrorHandlingMiddleware) Process(ctx *MiddlewareContext) error {
	// This middleware runs after all others to handle accumulated errors
	if !ctx.HasErrors() {
		return nil
	}

	errors := ctx.Errors
	if len(errors) > e.maxErrors {
		e.logger.Error("too many errors in middleware chain",
			zap.Int("error_count", len(errors)),
			zap.Int("max_errors", e.maxErrors),
			zap.String("intent", ctx.IntentCode))
		return fmt.Errorf("too many errors occurred during processing")
	}

	// Transform errors to user-friendly messages
	userMessages := make([]string, 0)
	for _, err := range errors {
		userMsg := e.transformError(err)
		userMessages = append(userMessages, userMsg)
	}

	ctx.SetData("user_error_messages", userMessages)
	ctx.SetMetadata("error_count", len(errors))
	ctx.SetMetadata("errors_processed", true)

	if !e.continueOnError {
		return fmt.Errorf("middleware chain failed with %d errors", len(errors))
	}

	e.logger.Warn("errors handled in middleware chain",
		zap.Int("error_count", len(errors)),
		zap.Strings("user_messages", userMessages),
		zap.String("intent", ctx.IntentCode))

	return nil
}

// transformError transforms technical errors to user-friendly messages
func (e *ErrorHandlingMiddleware) transformError(err error) string {
	errMsg := err.Error()

	for pattern, userMsg := range e.errorTransforms {
		if strings.Contains(strings.ToLower(errMsg), strings.ToLower(pattern)) {
			return userMsg
		}
	}

	// Default transformation - remove technical details
	if strings.Contains(errMsg, ":") {
		parts := strings.Split(errMsg, ":")
		return strings.TrimSpace(parts[len(parts)-1])
	}

	return errMsg
}
