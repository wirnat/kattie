package kattie

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/wirnat/kattie/types"
)

// Intent defines the interface that all custom functions must implement
type Intent interface {
	// Code returns the unique identifier for this intent
	Code() string

	// Description returns a human-readable description of what this intent does
	Description() string

	// Parameters returns the parameter schema for this intent
	Parameters() interface{}

	// Handle executes the intent with the provided parameters
	Handle(ctx context.Context, params map[string]interface{}) (*IntentResponse, error)
}

// IntentResponse represents the response from an intent execution
type IntentResponse struct {
	Success  bool                   `json:"success"`
	Data     interface{}            `json:"data,omitempty"`
	Message  string                 `json:"message,omitempty"`
	Error    string                 `json:"error,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// IntentExecution represents a completed intent execution with full context
type IntentExecution struct {
	IntentCode    string                 `json:"intent_code"`
	ToolCallID    string                 `json:"tool_call_id"`
	Parameters    map[string]interface{} `json:"parameters"`
	Response      *IntentResponse        `json:"response"`
	ExecutionTime time.Duration          `json:"execution_time"`
	Timestamp     time.Time              `json:"timestamp"`
	SessionID     string                 `json:"session_id"`
	Success       bool                   `json:"success"`
	ErrorMessage  string                 `json:"error_message,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"` // Middleware and execution metadata
}

// IntentRegistry manages registered intents and their metadata
type IntentRegistry struct {
	intents  map[string]Intent          // intent_code -> Intent
	metadata map[string]*IntentMetadata // intent_code -> metadata
	tools    map[string]*types.Tool     // intent_code -> LLM tool definition
}

// IntentMetadata holds metadata about a registered intent
type IntentMetadata struct {
	Code         string                 `json:"code"`
	Description  string                 `json:"description"`
	Category     string                 `json:"category,omitempty"`
	Version      string                 `json:"version,omitempty"`
	Author       string                 `json:"author,omitempty"`
	Tags         []string               `json:"tags,omitempty"`
	Examples     []IntentExample        `json:"examples,omitempty"`
	Parameters   interface{}            `json:"parameters"`
	Schema       map[string]interface{} `json:"schema"`
	RegisteredAt time.Time              `json:"registered_at"`
	Enabled      bool                   `json:"enabled"`
}

// IntentExample provides usage examples for an intent
type IntentExample struct {
	Description    string                 `json:"description"`
	Parameters     map[string]interface{} `json:"parameters"`
	ExpectedResult string                 `json:"expected_result,omitempty"`
}

// IntentConfig holds configuration for intent system
type IntentConfig struct {
	Enabled                bool          `json:"enabled" yaml:"enabled"`
	MaxExecutionTime       time.Duration `json:"max_execution_time" yaml:"max_execution_time"`
	AllowParallelExecution bool          `json:"allow_parallel_execution" yaml:"allow_parallel_execution"`
	LogExecutions          bool          `json:"log_executions" yaml:"log_executions"`
	EnableValidation       bool          `json:"enable_validation" yaml:"enable_validation"`
	TrackExecutions        bool          `json:"track_executions" yaml:"track_executions"`
	MaxParameterSize       int           `json:"max_parameter_size" yaml:"max_parameter_size"`
	EnableDebugMode        bool          `json:"enable_debug_mode" yaml:"enable_debug_mode"`
}

// DefaultIntentConfig returns a default intent configuration
func DefaultIntentConfig() IntentConfig {
	return IntentConfig{
		Enabled:                true,
		MaxExecutionTime:       30 * time.Second,
		AllowParallelExecution: true,
		LogExecutions:          true,
		EnableValidation:       true,
		TrackExecutions:        true,
		MaxParameterSize:       1024 * 1024, // 1MB max parameter size
		EnableDebugMode:        false,
	}
}

// NewIntentRegistry creates a new intent registry
func NewIntentRegistry() *IntentRegistry {
	return &IntentRegistry{
		intents:  make(map[string]Intent),
		metadata: make(map[string]*IntentMetadata),
		tools:    make(map[string]*types.Tool),
	}
}

// RegisterIntent registers a new intent in the registry
func (ir *IntentRegistry) RegisterIntent(intent Intent, options ...IntentOption) error {
	code := intent.Code()
	if code == "" {
		return fmt.Errorf("intent code cannot be empty")
	}

	// Check for duplicate registration
	if _, exists := ir.intents[code]; exists {
		return fmt.Errorf("intent with code '%s' already registered", code)
	}

	// Create metadata
	metadata := &IntentMetadata{
		Code:         code,
		Description:  intent.Description(),
		Parameters:   intent.Parameters(),
		RegisteredAt: time.Now(),
		Enabled:      true,
	}

	// Apply options
	for _, option := range options {
		option(metadata)
	}

	// Generate JSON schema from parameters
	schema, err := generateJSONSchema(intent.Parameters())
	if err != nil {
		return fmt.Errorf("failed to generate schema for intent '%s': %w", code, err)
	}
	metadata.Schema = schema

	// Generate LLM tool definition
	tool := &types.Tool{
		Type: "function",
		Function: types.ToolFunction{
			Name:        code,
			Description: intent.Description(),
			Parameters:  schema,
		},
	}

	// Store intent, metadata, and tool
	ir.intents[code] = intent
	ir.metadata[code] = metadata
	ir.tools[code] = tool

	return nil
}

// GetIntent retrieves an intent by code
func (ir *IntentRegistry) GetIntent(code string) (Intent, bool) {
	intent, exists := ir.intents[code]
	return intent, exists
}

// GetIntentMetadata retrieves metadata for an intent
func (ir *IntentRegistry) GetIntentMetadata(code string) (*IntentMetadata, bool) {
	metadata, exists := ir.metadata[code]
	return metadata, exists
}

// GetIntentTool retrieves the LLM tool definition for an intent
func (ir *IntentRegistry) GetIntentTool(code string) (*types.Tool, bool) {
	tool, exists := ir.tools[code]
	return tool, exists
}

// ListIntents returns all registered intent codes
func (ir *IntentRegistry) ListIntents() []string {
	codes := make([]string, 0, len(ir.intents))
	for code := range ir.intents {
		if ir.metadata[code].Enabled {
			codes = append(codes, code)
		}
	}
	return codes
}

// GetTools returns all LLM tool definitions for enabled intents
func (ir *IntentRegistry) GetTools() []types.Tool {
	tools := make([]types.Tool, 0, len(ir.tools))
	for code, tool := range ir.tools {
		if ir.metadata[code].Enabled {
			tools = append(tools, *tool)
		}
	}
	return tools
}

// EnableIntent enables an intent for execution
func (ir *IntentRegistry) EnableIntent(code string) error {
	metadata, exists := ir.metadata[code]
	if !exists {
		return fmt.Errorf("intent '%s' not found", code)
	}
	metadata.Enabled = true
	return nil
}

// DisableIntent disables an intent from execution
func (ir *IntentRegistry) DisableIntent(code string) error {
	metadata, exists := ir.metadata[code]
	if !exists {
		return fmt.Errorf("intent '%s' not found", code)
	}
	metadata.Enabled = false
	return nil
}

// IntentOption allows customization of intent metadata during registration
type IntentOption func(*IntentMetadata)

// WithCategory sets the category for an intent
func WithCategory(category string) IntentOption {
	return func(m *IntentMetadata) {
		m.Category = category
	}
}

// WithVersion sets the version for an intent
func WithVersion(version string) IntentOption {
	return func(m *IntentMetadata) {
		m.Version = version
	}
}

// WithAuthor sets the author for an intent
func WithAuthor(author string) IntentOption {
	return func(m *IntentMetadata) {
		m.Author = author
	}
}

// WithTags sets tags for an intent
func WithTags(tags ...string) IntentOption {
	return func(m *IntentMetadata) {
		m.Tags = tags
	}
}

// WithExamples sets examples for an intent
func WithExamples(examples ...IntentExample) IntentOption {
	return func(m *IntentMetadata) {
		m.Examples = examples
	}
}

// generateJSONSchema generates a JSON schema from a Go struct using reflection
func generateJSONSchema(params interface{}) (map[string]interface{}, error) {
	if params == nil {
		return map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		}, nil
	}

	// Get the type of the parameters
	t := reflect.TypeOf(params)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("parameters must be a struct or struct pointer")
	}

	properties := make(map[string]interface{})
	required := make([]string, 0)

	// Iterate through struct fields
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Get field name (use json tag if available)
		fieldName := field.Name
		if jsonTag := field.Tag.Get("json"); jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" && parts[0] != "-" {
				fieldName = parts[0]
			}
		}

		// Generate property schema
		property := generatePropertySchema(field.Type, field.Tag)
		properties[fieldName] = property

		// Check if field is required
		if isRequired(field.Tag) {
			required = append(required, fieldName)
		}
	}

	schema := map[string]interface{}{
		"type":       "object",
		"properties": properties,
	}

	if len(required) > 0 {
		schema["required"] = required
	}

	return schema, nil
}

// generatePropertySchema generates schema for a single property
func generatePropertySchema(t reflect.Type, tag reflect.StructTag) map[string]interface{} {
	property := make(map[string]interface{})

	// Handle pointer types
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Map Go types to JSON schema types
	switch t.Kind() {
	case reflect.String:
		property["type"] = "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		property["type"] = "integer"
	case reflect.Float32, reflect.Float64:
		property["type"] = "number"
	case reflect.Bool:
		property["type"] = "boolean"
	case reflect.Slice, reflect.Array:
		property["type"] = "array"
		property["items"] = generatePropertySchema(t.Elem(), "")
	case reflect.Map:
		property["type"] = "object"
	case reflect.Struct:
		// For nested structs, we could recursively generate schema
		// For now, treat as generic object
		property["type"] = "object"
	default:
		property["type"] = "string" // Default fallback
	}

	// Add validation from struct tags
	if desc := tag.Get("description"); desc != "" {
		property["description"] = desc
	}

	if example := tag.Get("example"); example != "" {
		property["example"] = example
	}

	if enum := tag.Get("enum"); enum != "" {
		enumValues := strings.Split(enum, ",")
		property["enum"] = enumValues
	}

	if minStr := tag.Get("min"); minStr != "" {
		property["minimum"] = minStr
	}

	if maxStr := tag.Get("max"); maxStr != "" {
		property["maximum"] = maxStr
	}

	if pattern := tag.Get("pattern"); pattern != "" {
		property["pattern"] = pattern
	}

	return property
}

// isRequired checks if a field is required based on struct tags
func isRequired(tag reflect.StructTag) bool {
	// Check validate tag
	if validateTag := tag.Get("validate"); validateTag != "" {
		return strings.Contains(validateTag, "required")
	}

	// Check json tag for omitempty
	if jsonTag := tag.Get("json"); jsonTag != "" {
		return !strings.Contains(jsonTag, "omitempty")
	}

	// Default to not required
	return false
}

// ValidateParameters validates parameters against the intent's schema
func ValidateParameters(intent Intent, params map[string]interface{}) error {
	// Generate schema
	schema, err := generateJSONSchema(intent.Parameters())
	if err != nil {
		return fmt.Errorf("failed to generate validation schema: %w", err)
	}

	// Basic validation - could be enhanced with a proper JSON schema validator
	return validateAgainstSchema(params, schema)
}

// validateAgainstSchema performs basic validation against a JSON schema
func validateAgainstSchema(data map[string]interface{}, schema map[string]interface{}) error {
	// Get required fields
	required, _ := schema["required"].([]string)
	for _, field := range required {
		if _, exists := data[field]; !exists {
			return fmt.Errorf("required field '%s' is missing", field)
		}
	}

	// Get properties schema
	properties, ok := schema["properties"].(map[string]interface{})
	if !ok {
		return nil
	}

	// Validate each provided field
	for field, value := range data {
		propertySchema, exists := properties[field]
		if !exists {
			continue // Allow additional properties for now
		}

		if err := validateValue(value, propertySchema.(map[string]interface{}), field); err != nil {
			return err
		}
	}

	return nil
}

// validateValue validates a single value against its property schema
func validateValue(value interface{}, schema map[string]interface{}, fieldName string) error {
	expectedType, _ := schema["type"].(string)

	switch expectedType {
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("field '%s' must be a string", fieldName)
		}
	case "integer":
		switch value.(type) {
		case int, int32, int64, float64: // JSON unmarshalling might give us float64
			// Accept these as valid integers
		default:
			return fmt.Errorf("field '%s' must be an integer", fieldName)
		}
	case "number":
		switch value.(type) {
		case int, int32, int64, float32, float64:
			// Accept these as valid numbers
		default:
			return fmt.Errorf("field '%s' must be a number", fieldName)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("field '%s' must be a boolean", fieldName)
		}
	case "array":
		if _, ok := value.([]interface{}); !ok {
			return fmt.Errorf("field '%s' must be an array", fieldName)
		}
	case "object":
		if _, ok := value.(map[string]interface{}); !ok {
			return fmt.Errorf("field '%s' must be an object", fieldName)
		}
	}

	return nil
}
