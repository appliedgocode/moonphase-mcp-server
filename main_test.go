package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestCalculateMoonPhase(t *testing.T) {
	// Test with a known date
	testTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	result := calculateMoonPhase(testTime)

	if result.MoonAge < 0 || result.MoonAge >= 29.53059 {
		t.Errorf("Moon age should be between 0 and 29.53059, got %f", result.MoonAge)
	}

	if result.Illumination < 0 || result.Illumination > 100 {
		t.Errorf("Illumination should be between 0 and 100, got %d", result.Illumination)
	}
}

func TestHandleMoonPhase(t *testing.T) {
	tests := []struct {
		name   string
		params any
		hasErr bool
	}{
		{
			name:   "no parameters",
			params: nil,
			hasErr: false,
		},
		{
			name: "valid datetime",
			params: map[string]any{
				"datetime": "2024-01-01T12:00:00Z",
			},
			hasErr: false,
		},
		{
			name: "invalid datetime format",
			params: map[string]any{
				"datetime": "invalid-date",
			},
			hasErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := handleMoonPhase(tt.params)

			if tt.hasErr && err == nil {
				t.Error("Expected error but got none")
			}

			if !tt.hasErr && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			if !tt.hasErr {
				moonResult, ok := result.(MoonPhaseResult)
				if !ok {
					t.Error("Result should be MoonPhaseResult")
				}

				if moonResult.Illumination < 0 || moonResult.Illumination > 100 {
					t.Errorf("Illumination should be 0-100, got %d", moonResult.Illumination)
				}
			}
		})
	}
}

func TestProcessRequest(t *testing.T) {
	tests := []struct {
		name     string
		request  MCPRequest
		hasError bool
	}{
		{
			name: "valid moon_phase request",
			request: MCPRequest{
				Method: "moon_phase",
				ID:     1,
			},
			hasError: false,
		},
		{
			name: "unknown method",
			request: MCPRequest{
				Method: "unknown_method",
				ID:     2,
			},
			hasError: true,
		},
		{
			name: "tools/list request",
			request: MCPRequest{
				Method: "tools/list",
				ID:     3,
			},
			hasError: false,
		},
		{
			name: "tools/call with moon_phase",
			request: MCPRequest{
				Method: "tools/call",
				Params: map[string]any{
					"name":      "moon_phase",
					"arguments": map[string]any{},
				},
				ID: 4,
			},
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := processRequest(tt.request)

			if tt.hasError && response.Error == nil {
				t.Error("Expected error but got none")
			}

			if !tt.hasError && response.Error != nil {
				t.Errorf("Unexpected error: %v", response.Error)
			}

			if response.ID != tt.request.ID {
				t.Errorf("Response ID should match request ID")
			}
		})
	}
}

func TestHandleListTools(t *testing.T) {
	result := handleListTools()
	
	if len(result.Tools) != 1 {
		t.Errorf("Expected 1 tool, got %d", len(result.Tools))
	}
	
	tool := result.Tools[0]
	if tool.Name != "moon_phase" {
		t.Errorf("Expected tool name 'moon_phase', got '%s'", tool.Name)
	}
	
	if tool.Description == "" {
		t.Error("Tool description should not be empty")
	}
	
	if tool.InputSchema == nil {
		t.Error("Tool input schema should not be nil")
	}
}

func TestJSONSerialization(t *testing.T) {
	result := MoonPhaseResult{
		MoonAge:      15.5,
		Illumination: 75,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Errorf("Failed to marshal result: %v", err)
	}

	var unmarshaled MoonPhaseResult
	err = json.Unmarshal(data, &unmarshaled)
	if err != nil {
		t.Errorf("Failed to unmarshal result: %v", err)
	}

	if unmarshaled.MoonAge != result.MoonAge {
		t.Errorf("MoonAge mismatch: expected %f, got %f", result.MoonAge, unmarshaled.MoonAge)
	}

	if unmarshaled.Illumination != result.Illumination {
		t.Errorf("Illumination mismatch: expected %d, got %d", result.Illumination, unmarshaled.Illumination)
	}
}
