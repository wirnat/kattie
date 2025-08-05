package kattie

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/wirnat/kattie/types"
	"go.uber.org/zap"
)

// IntentManager manages intent registration, execution, and integration with LLM providers
type IntentManager struct {
	registry          *IntentRegistry
	config            IntentConfig
	logger            *zap.Logger
	executions        map[string]*IntentExecution // execution_id -> execution
	executionsMutex   sync.RWMutex
	usageTracker      *UsageTracker      // Optional usage tracking
	middlewareManager *MiddlewareManager // Optional middleware system
}

// NewIntentManager creates a new intent manager
func NewIntentManager(config IntentConfig, logger *zap.Logger, usageTracker *UsageTracker, middlewareManager *MiddlewareManager) *IntentManager {
	return &IntentManager{
		registry:          NewIntentRegistry(),
		config:            config,
		logger:            logger,
		executions:        make(map[string]*IntentExecution),
		usageTracker:      usageTracker,
		middlewareManager: middlewareManager,
	}
}

// RegisterIntent registers a new intent
func (im *IntentManager) RegisterIntent(intent Intent, options ...IntentOption) error {
	if !im.config.Enabled {
		return fmt.Errorf("intent system is disabled")
	}

	if err := im.registry.RegisterIntent(intent, options...); err != nil {
		return err
	}

	im.logger.Info("intent registered",
		zap.String("code", intent.Code()),
		zap.String("description", intent.Description()))

	return nil
}

// GetIntentTools returns all available intent tools for LLM
func (im *IntentManager) GetIntentTools() []types.Tool {
	if !im.config.Enabled {
		return []types.Tool{}
	}
	return im.registry.GetTools()
}

// ExecuteIntent executes an intent from a tool call
func (im *IntentManager) ExecuteIntent(ctx context.Context, toolCall types.ToolCall, sessionID string) (*IntentExecution, error) {
	if !im.config.Enabled {
		return nil, fmt.Errorf("intent system is disabled")
	}

	startTime := time.Now()

	// Create execution context with timeout
	execCtx, cancel := context.WithTimeout(ctx, im.config.MaxExecutionTime)
	defer cancel()

	execution := &IntentExecution{
		IntentCode: toolCall.Function.Name,
		ToolCallID: toolCall.ID,
		Timestamp:  startTime,
		SessionID:  sessionID,
	}

	// Parse parameters
	var params map[string]interface{}
	if toolCall.Function.Arguments != "" {
		if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &params); err != nil {
			execution.Success = false
			execution.ErrorMessage = fmt.Sprintf("failed to parse parameters: %v", err)
			execution.Response = &IntentResponse{
				Success: false,
				Error:   execution.ErrorMessage,
			}
			im.recordExecution(execution)
			return execution, fmt.Errorf("invalid tool call parameters: %w", err)
		}
	}
	execution.Parameters = params

	// Get intent
	intent, exists := im.registry.GetIntent(toolCall.Function.Name)
	if !exists {
		execution.Success = false
		execution.ErrorMessage = fmt.Sprintf("intent '%s' not found", toolCall.Function.Name)
		execution.Response = &IntentResponse{
			Success: false,
			Error:   execution.ErrorMessage,
		}
		im.recordExecution(execution)
		return execution, fmt.Errorf("intent not found: %s", toolCall.Function.Name)
	}

	// Check if intent is enabled
	if metadata, exists := im.registry.GetIntentMetadata(toolCall.Function.Name); !exists || !metadata.Enabled {
		execution.Success = false
		execution.ErrorMessage = fmt.Sprintf("intent '%s' is disabled", toolCall.Function.Name)
		execution.Response = &IntentResponse{
			Success: false,
			Error:   execution.ErrorMessage,
		}
		im.recordExecution(execution)
		return execution, fmt.Errorf("intent is disabled: %s", toolCall.Function.Name)
	}

	// Execute middleware chain if middleware manager is available
	if im.middlewareManager != nil {
		middlewareCtx := NewMiddlewareContext(execCtx, sessionID, toolCall.Function.Name, &toolCall)
		middlewareCtx.Intent = intent
		middlewareCtx.Parameters = params

		// Extract additional context if available
		if userID, exists := middlewareCtx.GetData("user_id"); exists {
			if userIDStr, ok := userID.(string); ok {
				middlewareCtx.UserID = userIDStr
			}
		}

		// Extract auth token if available
		if authToken, exists := middlewareCtx.GetData("auth_token"); exists {
			if tokenStr, ok := authToken.(string); ok {
				middlewareCtx.AuthToken = tokenStr
			}
		}

		// Execute middleware chain
		if err := im.middlewareManager.ExecuteMiddlewareChain(middlewareCtx); err != nil {
			execution.Success = false
			execution.ErrorMessage = fmt.Sprintf("middleware chain failed: %v", err)
			execution.Response = &IntentResponse{
				Success: false,
				Error:   execution.ErrorMessage,
			}
			im.recordExecution(execution)

			im.logger.Error("middleware chain execution failed",
				zap.String("intent", toolCall.Function.Name),
				zap.String("tool_call_id", toolCall.ID),
				zap.Error(err))

			return execution, err
		}

		// Check if middleware aborted execution
		if middlewareCtx.AbortExecution {
			execution.Success = false
			execution.ErrorMessage = "execution aborted by middleware"
			if middlewareCtx.HasErrors() {
				execution.ErrorMessage = middlewareCtx.GetFirstError().Error()
			}
			execution.Response = &IntentResponse{
				Success: false,
				Error:   execution.ErrorMessage,
			}
			im.recordExecution(execution)
			return execution, fmt.Errorf("execution aborted by middleware")
		}

		// Update parameters from middleware if modified
		if len(middlewareCtx.Parameters) > 0 {
			params = middlewareCtx.Parameters
		}

		// Add middleware processing time to execution metadata
		execution.Metadata = map[string]interface{}{
			"middleware_times":       middlewareCtx.MiddlewareTimes,
			"middleware_total_time":  middlewareCtx.GetTotalProcessingTime().Milliseconds(),
			"middleware_warnings":    middlewareCtx.Warnings,
			"middleware_permissions": middlewareCtx.Permissions,
		}
	}

	// Validate parameters if enabled
	if im.config.EnableValidation {
		if err := ValidateParameters(intent, params); err != nil {
			execution.Success = false
			execution.ErrorMessage = fmt.Sprintf("parameter validation failed: %v", err)
			execution.Response = &IntentResponse{
				Success: false,
				Error:   execution.ErrorMessage,
			}
			im.recordExecution(execution)
			return execution, fmt.Errorf("parameter validation failed: %w", err)
		}
	}

	// Check parameter size limit
	if im.config.MaxParameterSize > 0 {
		if paramData, err := json.Marshal(params); err == nil {
			if len(paramData) > im.config.MaxParameterSize {
				execution.Success = false
				execution.ErrorMessage = fmt.Sprintf("parameters exceed size limit of %d bytes", im.config.MaxParameterSize)
				execution.Response = &IntentResponse{
					Success: false,
					Error:   execution.ErrorMessage,
				}
				im.recordExecution(execution)
				return execution, fmt.Errorf("parameters too large")
			}
		}
	}

	// Execute intent
	im.logger.Info("executing intent",
		zap.String("intent", toolCall.Function.Name),
		zap.String("tool_call_id", toolCall.ID),
		zap.String("session_id", sessionID))

	response, err := intent.Handle(execCtx, params)
	execution.ExecutionTime = time.Since(startTime)

	if err != nil {
		execution.Success = false
		execution.ErrorMessage = err.Error()
		execution.Response = &IntentResponse{
			Success: false,
			Error:   err.Error(),
		}

		im.logger.Error("intent execution failed",
			zap.String("intent", toolCall.Function.Name),
			zap.Error(err),
			zap.Duration("execution_time", execution.ExecutionTime))
	} else {
		execution.Success = true
		execution.Response = response

		im.logger.Info("intent executed successfully",
			zap.String("intent", toolCall.Function.Name),
			zap.Duration("execution_time", execution.ExecutionTime))
	}

	// Record execution
	im.recordExecution(execution)

	return execution, err
}

// ProcessToolCalls processes multiple tool calls from an LLM response
func (im *IntentManager) ProcessToolCalls(ctx context.Context, toolCalls []types.ToolCall, sessionID string) ([]*IntentExecution, error) {
	if !im.config.Enabled || len(toolCalls) == 0 {
		return []*IntentExecution{}, nil
	}

	var executions []*IntentExecution
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errors []error

	for _, toolCall := range toolCalls {
		if im.config.AllowParallelExecution {
			// Execute in parallel
			wg.Add(1)
			go func(tc types.ToolCall) {
				defer wg.Done()
				execution, err := im.ExecuteIntent(ctx, tc, sessionID)

				mu.Lock()
				executions = append(executions, execution)
				if err != nil {
					errors = append(errors, err)
				}
				mu.Unlock()
			}(toolCall)
		} else {
			// Execute sequentially
			execution, err := im.ExecuteIntent(ctx, toolCall, sessionID)
			executions = append(executions, execution)
			if err != nil {
				errors = append(errors, err)
			}
		}
	}

	if im.config.AllowParallelExecution {
		wg.Wait()
	}

	// Return executions and any errors
	if len(errors) > 0 {
		return executions, fmt.Errorf("%d out of %d tool calls failed", len(errors), len(toolCalls))
	}

	return executions, nil
}

// GenerateToolResponse generates LLM tool response messages from intent executions
func (im *IntentManager) GenerateToolResponse(executions []*IntentExecution) []types.Message {
	messages := make([]types.Message, 0, len(executions))

	for _, execution := range executions {
		// Convert response to string
		var content string
		if execution.Response != nil {
			if execution.Response.Success {
				if execution.Response.Message != "" {
					content = execution.Response.Message
				} else if execution.Response.Data != nil {
					if dataJSON, err := json.Marshal(execution.Response.Data); err == nil {
						content = string(dataJSON)
					} else {
						content = fmt.Sprintf("%v", execution.Response.Data)
					}
				} else {
					content = "Intent executed successfully"
				}
			} else {
				content = execution.Response.Error
			}
		} else {
			content = execution.ErrorMessage
		}

		message := types.Message{
			ID:         fmt.Sprintf("tool_%s_%d", execution.ToolCallID, execution.Timestamp.Unix()),
			Role:       types.RoleTool,
			Content:    content,
			ToolCallID: execution.ToolCallID,
			Timestamp:  execution.Timestamp,
			Metadata: map[string]interface{}{
				"intent_code":    execution.IntentCode,
				"execution_time": execution.ExecutionTime.Milliseconds(),
				"success":        execution.Success,
			},
		}

		messages = append(messages, message)
	}

	return messages
}

// recordExecution records an intent execution for tracking and analytics
func (im *IntentManager) recordExecution(execution *IntentExecution) {
	if !im.config.TrackExecutions {
		return
	}

	// Store in memory (could be persisted to Redis in the future)
	im.executionsMutex.Lock()
	im.executions[fmt.Sprintf("%s_%d", execution.ToolCallID, execution.Timestamp.Unix())] = execution
	im.executionsMutex.Unlock()

	// Log execution
	if im.config.LogExecutions {
		fields := []zap.Field{
			zap.String("intent_code", execution.IntentCode),
			zap.String("tool_call_id", execution.ToolCallID),
			zap.String("session_id", execution.SessionID),
			zap.Bool("success", execution.Success),
			zap.Duration("execution_time", execution.ExecutionTime),
		}

		if !execution.Success {
			fields = append(fields, zap.String("error", execution.ErrorMessage))
		}

		if execution.Success {
			im.logger.Info("intent execution completed", fields...)
		} else {
			im.logger.Warn("intent execution failed", fields...)
		}
	}

	// Track usage if usage tracker is available
	if im.usageTracker != nil {
		// Create a usage entry for intent execution
		// This could be expanded to track intent-specific metrics
		go func() {
			// You could track intent usage here
			// For now, we'll just log it
			im.logger.Debug("intent usage tracked",
				zap.String("intent_code", execution.IntentCode),
				zap.Duration("execution_time", execution.ExecutionTime))
		}()
	}
}

// GetExecutionHistory returns recent intent executions
func (im *IntentManager) GetExecutionHistory(limit int) []*IntentExecution {
	im.executionsMutex.RLock()
	defer im.executionsMutex.RUnlock()

	executions := make([]*IntentExecution, 0, len(im.executions))
	for _, execution := range im.executions {
		executions = append(executions, execution)
	}

	// Sort by timestamp (most recent first)
	// This is a simple implementation - could be optimized
	for i := 0; i < len(executions)-1; i++ {
		for j := i + 1; j < len(executions); j++ {
			if executions[i].Timestamp.Before(executions[j].Timestamp) {
				executions[i], executions[j] = executions[j], executions[i]
			}
		}
	}

	if limit > 0 && len(executions) > limit {
		executions = executions[:limit]
	}

	return executions
}

// GetIntentStats returns statistics about intent usage
func (im *IntentManager) GetIntentStats() map[string]IntentStats {
	im.executionsMutex.RLock()
	defer im.executionsMutex.RUnlock()

	stats := make(map[string]IntentStats)

	for _, execution := range im.executions {
		stat, exists := stats[execution.IntentCode]
		if !exists {
			stat = IntentStats{
				IntentCode: execution.IntentCode,
			}
		}

		stat.TotalExecutions++
		stat.TotalExecutionTime += execution.ExecutionTime

		if execution.Success {
			stat.SuccessfulExecutions++
		} else {
			stat.FailedExecutions++
		}

		if stat.AverageExecutionTime == 0 {
			stat.AverageExecutionTime = execution.ExecutionTime
		} else {
			stat.AverageExecutionTime = (stat.AverageExecutionTime + execution.ExecutionTime) / 2
		}

		if execution.ExecutionTime > stat.MaxExecutionTime {
			stat.MaxExecutionTime = execution.ExecutionTime
		}

		if stat.MinExecutionTime == 0 || execution.ExecutionTime < stat.MinExecutionTime {
			stat.MinExecutionTime = execution.ExecutionTime
		}

		if stat.LastExecution.IsZero() || execution.Timestamp.After(stat.LastExecution) {
			stat.LastExecution = execution.Timestamp
		}

		stats[execution.IntentCode] = stat
	}

	return stats
}

// IntentStats holds statistics about an intent's usage
type IntentStats struct {
	IntentCode           string        `json:"intent_code"`
	TotalExecutions      int           `json:"total_executions"`
	SuccessfulExecutions int           `json:"successful_executions"`
	FailedExecutions     int           `json:"failed_executions"`
	AverageExecutionTime time.Duration `json:"average_execution_time"`
	MinExecutionTime     time.Duration `json:"min_execution_time"`
	MaxExecutionTime     time.Duration `json:"max_execution_time"`
	TotalExecutionTime   time.Duration `json:"total_execution_time"`
	LastExecution        time.Time     `json:"last_execution"`
	SuccessRate          float64       `json:"success_rate"`
}

// CalculateSuccessRate calculates the success rate for intent stats
func (is *IntentStats) CalculateSuccessRate() {
	if is.TotalExecutions > 0 {
		is.SuccessRate = float64(is.SuccessfulExecutions) / float64(is.TotalExecutions) * 100
	}
}

// IsEnabled checks if the intent system is enabled
func (im *IntentManager) IsEnabled() bool {
	return im.config.Enabled
}

// ListIntents returns all registered intent codes
func (im *IntentManager) ListIntents() []string {
	return im.registry.ListIntents()
}

// GetIntentMetadata returns metadata for a specific intent
func (im *IntentManager) GetIntentMetadata(code string) (*IntentMetadata, bool) {
	return im.registry.GetIntentMetadata(code)
}

// EnableIntent enables a specific intent
func (im *IntentManager) EnableIntent(code string) error {
	if err := im.registry.EnableIntent(code); err != nil {
		return err
	}
	im.logger.Info("intent enabled", zap.String("code", code))
	return nil
}

// DisableIntent disables a specific intent
func (im *IntentManager) DisableIntent(code string) error {
	if err := im.registry.DisableIntent(code); err != nil {
		return err
	}
	im.logger.Info("intent disabled", zap.String("code", code))
	return nil
}

// CleanupOldExecutions removes old execution records to prevent memory leaks
func (im *IntentManager) CleanupOldExecutions(maxAge time.Duration) {
	im.executionsMutex.Lock()
	defer im.executionsMutex.Unlock()

	cutoff := time.Now().Add(-maxAge)
	for key, execution := range im.executions {
		if execution.Timestamp.Before(cutoff) {
			delete(im.executions, key)
		}
	}
}

// GetConfig returns the current intent configuration
func (im *IntentManager) GetConfig() IntentConfig {
	return im.config
}

// UpdateConfig updates the intent configuration
func (im *IntentManager) UpdateConfig(config IntentConfig) {
	im.config = config
	im.logger.Info("intent configuration updated",
		zap.Bool("enabled", config.Enabled),
		zap.Duration("max_execution_time", config.MaxExecutionTime),
		zap.Bool("allow_parallel_execution", config.AllowParallelExecution))
}
