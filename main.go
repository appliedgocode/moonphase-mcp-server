package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"time"
)

// MCP Protocol structures
type MCPRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MoonPhaseParams struct {
	DateTime string `json:"datetime,omitempty"`
}

type MoonPhaseResult struct {
	Phase        string  `json:"phase"`
	Illumination float64 `json:"illumination"`
	DateTime     string  `json:"datetime"`
}

// Moon phase calculation
func calculateMoonPhase(t time.Time) (string, float64) {
	// Julian day calculation
	year := t.Year()
	month := int(t.Month())
	day := t.Day()

	if month <= 2 {
		year--
		month += 12
	}

	a := year / 100
	b := 2 - a + a/4

	jd := float64(int(365.25*float64(year+4716))) + float64(int(30.6001*float64(month+1))) + float64(day) + float64(b) - 1524.5

	// Days since new moon (J2000.0)
	daysSinceNewMoon := jd - 2451549.5
	newMoons := daysSinceNewMoon / 29.53058867

	// Get fractional part
	fraction := newMoons - math.Floor(newMoons)

	// Calculate illumination (0 = new moon, 0.5 = full moon)
	illumination := (1 - math.Cos(2*math.Pi*fraction)) / 2

	// Determine phase name
	var phase string
	if fraction < 0.125 {
		phase = "New Moon"
	} else if fraction < 0.375 {
		phase = "Waxing Crescent"
	} else if fraction < 0.625 {
		phase = "Full Moon"
	} else if fraction < 0.875 {
		phase = "Waning Crescent"
	} else {
		phase = "New Moon"
	}

	return phase, illumination
}

func handleMoonPhase(params interface{}) (interface{}, error) {
	var moonParams MoonPhaseParams

	// Parse parameters
	if params != nil {
		paramBytes, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("invalid parameters")
		}
		if err := json.Unmarshal(paramBytes, &moonParams); err != nil {
			return nil, fmt.Errorf("invalid parameters format")
		}
	}

	var targetTime time.Time
	var err error

	// Use provided datetime or current time
	if moonParams.DateTime != "" {
		targetTime, err = time.Parse(time.RFC3339, moonParams.DateTime)
		if err != nil {
			return nil, fmt.Errorf("invalid datetime format, use RFC3339")
		}
	} else {
		targetTime = time.Now()
	}

	phase, illumination := calculateMoonPhase(targetTime)

	return MoonPhaseResult{
		Phase:        phase,
		Illumination: illumination,
		DateTime:     targetTime.Format(time.RFC3339),
	}, nil
}

func handleRequest(req MCPRequest) MCPResponse {
	resp := MCPResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
	}

	switch req.Method {
	case "moon_phase":
		result, err := handleMoonPhase(req.Params)
		if err != nil {
			resp.Error = &MCPError{
				Code:    -32602,
				Message: err.Error(),
			}
		} else {
			resp.Result = result
		}
	default:
		resp.Error = &MCPError{
			Code:    -32601,
			Message: "Method not found",
		}
	}

	return resp
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var req MCPRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			// Send error response
			errorResp := MCPResponse{
				JSONRPC: "2.0",
				ID:      nil,
				Error: &MCPError{
					Code:    -32700,
					Message: "Parse error",
				},
			}
			respBytes, _ := json.Marshal(errorResp)
			fmt.Println(string(respBytes))
			continue
		}

		resp := handleRequest(req)
		respBytes, err := json.Marshal(resp)
		if err != nil {
			continue
		}

		fmt.Println(string(respBytes))
	}
}
