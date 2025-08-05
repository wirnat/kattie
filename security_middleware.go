package kattie

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

// SecurityMiddleware integrates the security system into the middleware chain
type SecurityMiddleware struct {
	securityManager *SecurityManager
	logger          *zap.Logger
	config          SecurityConfig
}

// NewSecurityMiddleware creates a new security middleware
func NewSecurityMiddleware(securityManager *SecurityManager, logger *zap.Logger) *SecurityMiddleware {
	return &SecurityMiddleware{
		securityManager: securityManager,
		logger:          logger,
		config:          securityManager.config,
	}
}

func (sm *SecurityMiddleware) Name() string {
	return "security"
}

func (sm *SecurityMiddleware) Priority() int {
	return 75 // Run after basic validation but before business logic
}

func (sm *SecurityMiddleware) Process(ctx *MiddlewareContext) error {
	if !sm.config.Enabled {
		return nil
	}

	// Extract security context information
	secCtx := &SecurityContext{
		ClientIP:        sm.extractClientIP(ctx),
		UserAgent:       sm.extractUserAgent(ctx),
		UserID:          ctx.UserID,
		SessionID:       ctx.SessionID,
		RequestContent:  sm.extractRequestContent(ctx),
		RequestMetadata: ctx.Metadata,
		Timestamp:       ctx.Timestamp,
	}

	// Perform security validation
	if err := sm.securityManager.ValidateRequest(ctx.Context, secCtx); err != nil {
		// Security validation failed
		sm.logSecurityViolation(ctx, secCtx, err)

		// Add security context to middleware context for debugging
		ctx.SetData("security_context", secCtx)
		ctx.SetData("security_blocked", true)
		ctx.SetData("security_reason", err.Error())

		// Set security metadata
		ctx.SetMetadata("security_score", secCtx.ThreatScore+secCtx.SpamScore)
		ctx.SetMetadata("security_violations", len(secCtx.SecurityViolations))
		ctx.SetMetadata("ip_reputation", secCtx.ReputationScore)

		ctx.AddError(fmt.Errorf("security validation failed: %w", err))
		ctx.AbortExecution = true
		return err
	}

	// Security passed - add context information for other middlewares
	ctx.SetData("security_context", secCtx)
	ctx.SetData("security_validated", true)

	// Set security metadata for monitoring
	ctx.SetMetadata("security_score", secCtx.ThreatScore+secCtx.SpamScore)
	ctx.SetMetadata("spam_score", secCtx.SpamScore)
	ctx.SetMetadata("threat_score", secCtx.ThreatScore)
	ctx.SetMetadata("ip_reputation", secCtx.ReputationScore)
	ctx.SetMetadata("is_suspicious", secCtx.IsSuspicious)
	ctx.SetMetadata("detected_patterns", secCtx.DetectedPatterns)

	// Add warnings for suspicious activity
	if secCtx.IsSuspicious {
		ctx.AddWarning("Suspicious activity detected")
	}

	if len(secCtx.DetectedPatterns) > 0 {
		ctx.AddWarning(fmt.Sprintf("Threat patterns detected: %v", secCtx.DetectedPatterns))
	}

	if secCtx.TriggerHoneypot {
		ctx.AddWarning("Honeypot triggered")
		ctx.SetMetadata("honeypot_triggered", true)
	}

	sm.logger.Debug("security validation passed",
		zap.String("client_ip", secCtx.ClientIP),
		zap.String("user_id", secCtx.UserID),
		zap.Float64("threat_score", secCtx.ThreatScore),
		zap.Float64("spam_score", secCtx.SpamScore),
		zap.Float64("reputation_score", secCtx.ReputationScore))

	return nil
}

// extractClientIP extracts client IP from various sources
func (sm *SecurityMiddleware) extractClientIP(ctx *MiddlewareContext) string {
	// Try to get from context data first
	if ip, exists := ctx.GetData("client_ip"); exists {
		if ipStr, ok := ip.(string); ok {
			return ipStr
		}
	}

	// Try to get from metadata
	if ip, exists := ctx.GetMetadata("client_ip"); exists {
		if ipStr, ok := ip.(string); ok {
			return ipStr
		}
	}

	// Try common headers (if available)
	if ctx.ClientIP != "" {
		return ctx.ClientIP
	}

	// Default to unknown
	return "unknown"
}

// extractUserAgent extracts user agent from request
func (sm *SecurityMiddleware) extractUserAgent(ctx *MiddlewareContext) string {
	// Try to get from context data
	if ua, exists := ctx.GetData("user_agent"); exists {
		if uaStr, ok := ua.(string); ok {
			return uaStr
		}
	}

	// Try to get from metadata
	if ua, exists := ctx.GetMetadata("user_agent"); exists {
		if uaStr, ok := ua.(string); ok {
			return uaStr
		}
	}

	// Try from context
	if ctx.UserAgent != "" {
		return ctx.UserAgent
	}

	return "unknown"
}

// extractRequestContent extracts request content for analysis
func (sm *SecurityMiddleware) extractRequestContent(ctx *MiddlewareContext) string {
	var content strings.Builder

	// Add intent code
	if ctx.IntentCode != "" {
		content.WriteString("Intent: ")
		content.WriteString(ctx.IntentCode)
		content.WriteString(" ")
	}

	// Add parameters as text
	if len(ctx.Parameters) > 0 {
		for key, value := range ctx.Parameters {
			content.WriteString(key)
			content.WriteString(": ")
			content.WriteString(fmt.Sprintf("%v", value))
			content.WriteString(" ")
		}
	}

	// Add any additional content from metadata
	if additionalContent, exists := ctx.GetData("request_content"); exists {
		if contentStr, ok := additionalContent.(string); ok {
			content.WriteString(contentStr)
		}
	}

	return strings.TrimSpace(content.String())
}

// logSecurityViolation logs security violations for monitoring
func (sm *SecurityMiddleware) logSecurityViolation(ctx *MiddlewareContext, secCtx *SecurityContext, err error) {
	fields := []zap.Field{
		zap.String("client_ip", secCtx.ClientIP),
		zap.String("user_id", secCtx.UserID),
		zap.String("session_id", secCtx.SessionID),
		zap.String("intent", ctx.IntentCode),
		zap.Float64("threat_score", secCtx.ThreatScore),
		zap.Float64("spam_score", secCtx.SpamScore),
		zap.Float64("reputation_score", secCtx.ReputationScore),
		zap.Strings("patterns", secCtx.DetectedPatterns),
		zap.Int("violations", len(secCtx.SecurityViolations)),
		zap.String("block_reason", secCtx.BlockReason),
		zap.Error(err),
	}

	if secCtx.IsBlocked {
		sm.logger.Error("security violation - access blocked", fields...)
	} else {
		sm.logger.Warn("security violation - suspicious activity", fields...)
	}
}

// IPWhitelistMiddleware provides IP-based whitelisting
type IPWhitelistMiddleware struct {
	whitelist   []string
	logger      *zap.Logger
	enabled     bool
	description string
}

// NewIPWhitelistMiddleware creates a new IP whitelist middleware
func NewIPWhitelistMiddleware(whitelist []string, logger *zap.Logger) *IPWhitelistMiddleware {
	return &IPWhitelistMiddleware{
		whitelist:   whitelist,
		logger:      logger,
		enabled:     true,
		description: "IP whitelist security middleware",
	}
}

func (iw *IPWhitelistMiddleware) Name() string {
	return "ip_whitelist"
}

func (iw *IPWhitelistMiddleware) Priority() int {
	return 25 // Very high priority - check whitelist early
}

func (iw *IPWhitelistMiddleware) Process(ctx *MiddlewareContext) error {
	if !iw.enabled {
		return nil
	}

	clientIP := ctx.ClientIP
	if clientIP == "" {
		// Try to extract from other sources
		if ip, exists := ctx.GetData("client_ip"); exists {
			if ipStr, ok := ip.(string); ok {
				clientIP = ipStr
			}
		}
	}

	if clientIP == "" || clientIP == "unknown" {
		// If we can't determine IP, allow but log warning
		iw.logger.Warn("unable to determine client IP for whitelist check")
		return nil
	}

	// Check if IP is in whitelist
	for _, whiteIP := range iw.whitelist {
		if clientIP == whiteIP {
			ctx.SetData("ip_whitelisted", true)
			ctx.SetMetadata("whitelist_match", whiteIP)
			iw.logger.Debug("IP whitelist match",
				zap.String("client_ip", clientIP),
				zap.String("whitelist_entry", whiteIP))
			return nil
		}

		// Check CIDR notation
		if strings.Contains(whiteIP, "/") {
			_, network, err := net.ParseCIDR(whiteIP)
			if err == nil {
				ip := net.ParseIP(clientIP)
				if ip != nil && network.Contains(ip) {
					ctx.SetData("ip_whitelisted", true)
					ctx.SetMetadata("whitelist_match", whiteIP)
					return nil
				}
			}
		}
	}

	// IP not in whitelist
	ctx.SetData("ip_whitelisted", false)

	// For now, just log - don't block (could be configurable)
	iw.logger.Info("IP not in whitelist",
		zap.String("client_ip", clientIP),
		zap.Strings("whitelist", iw.whitelist))

	return nil
}

// RequestSizeMiddleware limits request size for security
type RequestSizeMiddleware struct {
	maxSize int64
	logger  *zap.Logger
}

// NewRequestSizeMiddleware creates a new request size middleware
func NewRequestSizeMiddleware(maxSize int64, logger *zap.Logger) *RequestSizeMiddleware {
	return &RequestSizeMiddleware{
		maxSize: maxSize,
		logger:  logger,
	}
}

func (rs *RequestSizeMiddleware) Name() string {
	return "request_size_limit"
}

func (rs *RequestSizeMiddleware) Priority() int {
	return 30 // High priority - check size early
}

func (rs *RequestSizeMiddleware) Process(ctx *MiddlewareContext) error {
	// Calculate approximate request size
	requestSize := int64(0)

	// Size of intent code
	requestSize += int64(len(ctx.IntentCode))

	// Size of parameters (approximate)
	for key, value := range ctx.Parameters {
		requestSize += int64(len(key))
		requestSize += int64(len(fmt.Sprintf("%v", value)))
	}

	// Size of additional content
	if content, exists := ctx.GetData("request_content"); exists {
		if contentStr, ok := content.(string); ok {
			requestSize += int64(len(contentStr))
		}
	}

	ctx.SetMetadata("request_size", requestSize)

	if requestSize > rs.maxSize {
		rs.logger.Warn("request size limit exceeded",
			zap.Int64("request_size", requestSize),
			zap.Int64("max_size", rs.maxSize),
			zap.String("intent", ctx.IntentCode),
			zap.String("user_id", ctx.UserID))

		ctx.AddError(fmt.Errorf("request size %d exceeds limit %d", requestSize, rs.maxSize))
		ctx.AbortExecution = true
		return fmt.Errorf("request too large")
	}

	return nil
}

// SecurityHeadersMiddleware adds security headers and context
type SecurityHeadersMiddleware struct {
	logger *zap.Logger
}

// NewSecurityHeadersMiddleware creates a new security headers middleware
func NewSecurityHeadersMiddleware(logger *zap.Logger) *SecurityHeadersMiddleware {
	return &SecurityHeadersMiddleware{
		logger: logger,
	}
}

func (sh *SecurityHeadersMiddleware) Name() string {
	return "security_headers"
}

func (sh *SecurityHeadersMiddleware) Priority() int {
	return 40 // High priority - set security context early
}

func (sh *SecurityHeadersMiddleware) Process(ctx *MiddlewareContext) error {
	// Extract security-relevant headers and context

	// Set security timestamp
	ctx.SetMetadata("security_timestamp", time.Now().Unix())

	// Generate request fingerprint
	fingerprint := sh.generateRequestFingerprint(ctx)
	ctx.SetMetadata("request_fingerprint", fingerprint)

	// Set security flags
	ctx.SetMetadata("security_enabled", true)
	ctx.SetMetadata("security_version", "1.0")

	// Add correlation ID for security tracking
	correlationID := fmt.Sprintf("sec_%d_%s", time.Now().UnixNano(), ctx.RequestID)
	ctx.SetMetadata("security_correlation_id", correlationID)

	sh.logger.Debug("security headers processed",
		zap.String("request_id", ctx.RequestID),
		zap.String("correlation_id", correlationID),
		zap.String("fingerprint", fingerprint))

	return nil
}

// generateRequestFingerprint generates a fingerprint for the request
func (sh *SecurityHeadersMiddleware) generateRequestFingerprint(ctx *MiddlewareContext) string {
	var parts []string

	parts = append(parts, ctx.IntentCode)
	parts = append(parts, ctx.UserID)
	parts = append(parts, ctx.ClientIP)
	parts = append(parts, ctx.UserAgent)

	// Add parameter hash
	if len(ctx.Parameters) > 0 {
		paramStr := fmt.Sprintf("%v", ctx.Parameters)
		parts = append(parts, fmt.Sprintf("%x", paramStr)[:8])
	}

	return strings.Join(parts, ":")
}

// Helper function to extract IP from HTTP request (for reference)
func ExtractClientIPFromRequest(r *http.Request) string {
	// Check X-Forwarded-For header first
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		// Take the first IP in the list
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return strings.TrimSpace(xri)
	}

	// Check X-Client-IP header
	xci := r.Header.Get("X-Client-IP")
	if xci != "" {
		return strings.TrimSpace(xci)
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if strings.Contains(ip, ":") {
		host, _, err := net.SplitHostPort(ip)
		if err == nil {
			ip = host
		}
	}

	return ip
}

// Helper function to check if IP is private
func IsPrivateIP(ip string) bool {
	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"::1/128",
		"fe80::/10",
		"fc00::/7",
	}

	for _, cidrRange := range privateRanges {
		_, network, err := net.ParseCIDR(cidrRange)
		if err != nil {
			continue
		}
		parsedIP := net.ParseIP(ip)
		if parsedIP != nil && network.Contains(parsedIP) {
			return true
		}
	}

	return false
}
