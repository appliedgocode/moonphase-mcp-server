package main

import (
	"testing"
	"time"
)

func TestCalculateMoonPhase(t *testing.T) {
	// Test with a known date
	testTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	illumination := calculateMoonPhase(testTime)

	if illumination < 0 || illumination > 1 {
		t.Errorf("Illumination should be between 0 and 1, got %f", illumination)
	}
}

func TestHandleMoonPhase(t *testing.T) {
	// Test with no parameters (current time)
	result, err := handleMoonPhase(nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	moonResult, ok := result.(MoonPhaseResult)
	if !ok {
		t.Error("Expected MoonPhaseResult")
	}

	if moonResult.Illumination < 0 || moonResult.Illumination > 1 {
		t.Errorf("Illumination should be between 0 and 1, got %f", moonResult.Illumination)
	}

	// Test with specific datetime
	params := map[string]interface{}{
		"datetime": "2024-01-01T12:00:00Z",
	}

	result, err = handleMoonPhase(params)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	moonResult, ok = result.(MoonPhaseResult)
	if !ok {
		t.Error("Expected MoonPhaseResult")
	}

	if moonResult.Illumination < 0 || moonResult.Illumination > 1 {
		t.Errorf("Illumination should be between 0 and 1, got %f", moonResult.Illumination)
	}
}

func TestHandleRequest(t *testing.T) {
	req := MCPRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "moon_phase",
		Params: map[string]interface{}{
			"datetime": "2024-01-01T12:00:00Z",
		},
	}

	resp := handleRequest(req)

	if resp.Error != nil {
		t.Errorf("Expected no error, got %v", resp.Error)
	}

	if resp.Result == nil {
		t.Error("Expected result to be present")
	}

	// Test unknown method
	req.Method = "unknown_method"
	resp = handleRequest(req)

	if resp.Error == nil {
		t.Error("Expected error for unknown method")
	}

	if resp.Error.Code != -32601 {
		t.Errorf("Expected error code -32601, got %d", resp.Error.Code)
	}
}
