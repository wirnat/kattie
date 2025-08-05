package intents

import (
	"context"
	"fmt"
	"math"

	"github.com/wirnat/kattie"
)

// CalculatorIntent demonstrates a mathematical calculation intent
type CalculatorIntent struct{}

// CalculatorParams defines the parameters for the calculator intent
type CalculatorParams struct {
	Operation string  `json:"operation" validate:"required" enum:"add,subtract,multiply,divide,power,sqrt" description:"Mathematical operation to perform" example:"add"`
	A         float64 `json:"a" validate:"required" description:"First number" example:"10"`
	B         float64 `json:"b,omitempty" description:"Second number (not required for sqrt)" example:"5"`
}

// Code returns the unique identifier for this intent
func (c *CalculatorIntent) Code() string {
	return "calculate"
}

// Description returns a human-readable description
func (c *CalculatorIntent) Description() string {
	return "Perform mathematical calculations including basic arithmetic and some advanced operations"
}

// Parameters returns the parameter schema
func (c *CalculatorIntent) Parameters() interface{} {
	return CalculatorParams{}
}

// Handle executes the calculator intent
func (c *CalculatorIntent) Handle(ctx context.Context, params map[string]interface{}) (*kattie.IntentResponse, error) {
	// Extract parameters
	operation, ok := params["operation"].(string)
	if !ok || operation == "" {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "operation parameter is required",
		}, nil
	}

	// Get first number
	var a float64
	if aVal, exists := params["a"]; exists {
		switch v := aVal.(type) {
		case float64:
			a = v
		case int:
			a = float64(v)
		default:
			return &kattie.IntentResponse{
				Success: false,
				Error:   "parameter 'a' must be a number",
			}, nil
		}
	} else {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "parameter 'a' is required",
		}, nil
	}

	// Get second number (if needed)
	var b float64
	if bVal, exists := params["b"]; exists {
		switch v := bVal.(type) {
		case float64:
			b = v
		case int:
			b = float64(v)
		default:
			return &kattie.IntentResponse{
				Success: false,
				Error:   "parameter 'b' must be a number",
			}, nil
		}
	}

	// Perform calculation
	result, err := c.calculate(operation, a, b)
	if err != nil {
		return &kattie.IntentResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// Format result message
	var message string
	switch operation {
	case "add":
		message = fmt.Sprintf("%.2f + %.2f = %.2f", a, b, result)
	case "subtract":
		message = fmt.Sprintf("%.2f - %.2f = %.2f", a, b, result)
	case "multiply":
		message = fmt.Sprintf("%.2f × %.2f = %.2f", a, b, result)
	case "divide":
		message = fmt.Sprintf("%.2f ÷ %.2f = %.2f", a, b, result)
	case "power":
		message = fmt.Sprintf("%.2f^%.2f = %.2f", a, b, result)
	case "sqrt":
		message = fmt.Sprintf("√%.2f = %.2f", a, result)
	default:
		message = fmt.Sprintf("Result: %.2f", result)
	}

	return &kattie.IntentResponse{
		Success: true,
		Data: map[string]interface{}{
			"operation": operation,
			"a":         a,
			"b":         b,
			"result":    result,
		},
		Message: message,
		Metadata: map[string]interface{}{
			"precision": "2 decimal places",
			"type":      "mathematical_calculation",
		},
	}, nil
}

// calculate performs the actual mathematical operation
func (c *CalculatorIntent) calculate(operation string, a, b float64) (float64, error) {
	switch operation {
	case "add":
		return a + b, nil
	case "subtract":
		return a - b, nil
	case "multiply":
		return a * b, nil
	case "divide":
		if b == 0 {
			return 0, fmt.Errorf("division by zero is not allowed")
		}
		return a / b, nil
	case "power":
		result := math.Pow(a, b)
		if math.IsInf(result, 0) || math.IsNaN(result) {
			return 0, fmt.Errorf("result is too large or invalid")
		}
		return result, nil
	case "sqrt":
		if a < 0 {
			return 0, fmt.Errorf("cannot calculate square root of negative number")
		}
		return math.Sqrt(a), nil
	default:
		return 0, fmt.Errorf("unsupported operation: %s", operation)
	}
}
