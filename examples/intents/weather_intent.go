package intents

import (
	"context"
	"fmt"
	"strings"

	"github.com/wirnat/kattie"
)

// WeatherIntent demonstrates a simple intent that provides weather information
type WeatherIntent struct{}

// WeatherParams defines the parameters for the weather intent
type WeatherParams struct {
	Location string `json:"location" validate:"required" description:"The city or location to get weather for" example:"New York"`
	Unit     string `json:"unit,omitempty" enum:"celsius,fahrenheit" description:"Temperature unit" example:"celsius"`
}

// Code returns the unique identifier for this intent
func (w *WeatherIntent) Code() string {
	return "get_weather"
}

// Description returns a human-readable description
func (w *WeatherIntent) Description() string {
	return "Get current weather information for a specific location"
}

// Parameters returns the parameter schema
func (w *WeatherIntent) Parameters() interface{} {
	return WeatherParams{}
}

// Handle executes the weather intent
func (w *WeatherIntent) Handle(ctx context.Context, params map[string]interface{}) (*kattie.IntentResponse, error) {
	// Extract parameters
	location, ok := params["location"].(string)
	if !ok || location == "" {
		return &kattie.IntentResponse{
			Success: false,
			Error:   "location parameter is required",
		}, nil
	}

	unit := "celsius"
	if u, exists := params["unit"].(string); exists && u != "" {
		unit = u
	}

	// Mock weather data (in real implementation, you'd call a weather API)
	weatherData := generateMockWeather(location, unit)

	return &kattie.IntentResponse{
		Success: true,
		Data:    weatherData,
		Message: fmt.Sprintf("Current weather in %s: %s, %d°%s",
			location,
			weatherData["condition"],
			weatherData["temperature"],
			strings.ToUpper(unit[:1])),
		Metadata: map[string]interface{}{
			"source":    "mock_weather_service",
			"timestamp": "2024-01-15T10:30:00Z",
		},
	}, nil
}

// generateMockWeather generates mock weather data
func generateMockWeather(location string, unit string) map[string]interface{} {
	// Simple mock data based on location name
	var temp int
	var condition string

	locationLower := strings.ToLower(location)

	switch {
	case strings.Contains(locationLower, "miami") || strings.Contains(locationLower, "bangkok"):
		temp = 28
		condition = "Sunny"
	case strings.Contains(locationLower, "london") || strings.Contains(locationLower, "seattle"):
		temp = 12
		condition = "Cloudy"
	case strings.Contains(locationLower, "moscow") || strings.Contains(locationLower, "alaska"):
		temp = -5
		condition = "Snow"
	default:
		temp = 20
		condition = "Partly Cloudy"
	}

	// Convert to Fahrenheit if requested
	if unit == "fahrenheit" {
		temp = (temp * 9 / 5) + 32
	}

	return map[string]interface{}{
		"location":    location,
		"temperature": temp,
		"condition":   condition,
		"humidity":    65,
		"wind_speed":  10,
		"unit":        unit,
	}
}
