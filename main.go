package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type MCPRequest struct {
	Method string `json:"method"`
	Params any    `json:"params,omitempty"`
	ID     any    `json:"id,omitempty"`
}

type MCPResponse struct {
	Result any       `json:"result,omitempty"`
	Error  *MCPError `json:"error,omitempty"`
	ID     any       `json:"id,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type MoonPhaseParams struct {
	DateTime string `json:"datetime,omitempty"`
}

type MoonPhaseResult struct {
	MoonAge      float64 `json:"moon_age"`
	Illumination int     `json:"illumination"`
}

type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type ListToolsResult struct {
	Tools []ToolDefinition `json:"tools"`
}

func calculateMoonPhase(t time.Time) MoonPhaseResult {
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

	// Days since known new moon (January 6, 2000)
	daysSinceNewMoon := jd - 2451549.5

	// Lunar cycle is approximately 29.53059 days
	lunarCycle := 29.53059

	// Calculate moon age (days since last new moon)
	moonAge := math.Mod(daysSinceNewMoon, lunarCycle)
	if moonAge < 0 {
		moonAge += lunarCycle
	}

	// Calculate illumination percentage
	// 0 = new moon, 14.765 = full moon, 29.53 = new moon again
	phase := moonAge / lunarCycle * 2 * math.Pi
	illumination := int((1 - math.Cos(phase)) / 2 * 100)

	return MoonPhaseResult{
		MoonAge:      moonAge,
		Illumination: illumination,
	}
}

func handleMoonPhase(params any) (any, error) {
	var moonParams MoonPhaseParams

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

	if moonParams.DateTime != "" {
		targetTime, err = time.Parse(time.RFC3339, moonParams.DateTime)
		if err != nil {
			return nil, fmt.Errorf("invalid datetime format, use RFC3339")
		}
	} else {
		targetTime = time.Now()
	}

	result := calculateMoonPhase(targetTime)
	return result, nil
}

func handleListTools() ListToolsResult {
	return ListToolsResult{
		Tools: []ToolDefinition{
			{
				Name:        "moonphase",
				Description: "Calculate the phase of the moon for a given date and time, or current time if not specified. Returns moon age in days and illumination percentage.",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"datetime": map[string]any{
							"type":        "string",
							"description": "ISO 8601 datetime string (RFC3339 format). If not provided, uses current time.",
							"format":      "date-time",
						},
					},
					"additionalProperties": false,
				},
			},
		},
	}
}

func processRequest(req MCPRequest) MCPResponse {
	switch req.Method {
	case "tools/list":
		result := handleListTools()
		return MCPResponse{Result: result, ID: req.ID}

	case "tools/call":
		// Extract tool name and arguments from params
		if req.Params == nil {
			return MCPResponse{
				Error: &MCPError{Code: -32602, Message: "Missing parameters"},
				ID:    req.ID,
			}
		}

		paramMap, ok := req.Params.(map[string]any)
		if !ok {
			return MCPResponse{
				Error: &MCPError{Code: -32602, Message: "Invalid parameters format"},
				ID:    req.ID,
			}
		}

		toolName, ok := paramMap["name"].(string)
		if !ok {
			return MCPResponse{
				Error: &MCPError{Code: -32602, Message: "Missing tool name"},
				ID:    req.ID,
			}
		}

		if toolName == "moonphase" {
			arguments := paramMap["arguments"]
			result, err := handleMoonPhase(arguments)
			if err != nil {
				return MCPResponse{
					Error: &MCPError{Code: -32602, Message: err.Error()},
					ID:    req.ID,
				}
			}
			return MCPResponse{Result: result, ID: req.ID}
		}

		return MCPResponse{
			Error: &MCPError{Code: -32601, Message: "Unknown tool: " + toolName},
			ID:    req.ID,
		}

	case "moonphase":
		result, err := handleMoonPhase(req.Params)
		if err != nil {
			return MCPResponse{
				Error: &MCPError{Code: -32602, Message: err.Error()},
				ID:    req.ID,
			}
		}
		return MCPResponse{Result: result, ID: req.ID}

	default:
		return MCPResponse{
			Error: &MCPError{Code: -32601, Message: "Method not found"},
			ID:    req.ID,
		}
	}
}

func main() {
	// Set up signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	scanner := bufio.NewScanner(os.Stdin)

	// Run the server loop in a goroutine
	go func() {
		for scanner.Scan() {
			line := scanner.Text()
			if line == "" {
				continue
			}

			var req MCPRequest
			if err := json.Unmarshal([]byte(line), &req); err != nil {
				response := MCPResponse{
					Error: &MCPError{Code: -32700, Message: "Parse error"},
				}
				responseBytes, _ := json.Marshal(response)
				fmt.Println(string(responseBytes))
				continue
			}

			response := processRequest(req)
			responseBytes, _ := json.Marshal(response)
			fmt.Println(string(responseBytes))
		}
	}()

	// Wait for signal
	<-sigChan
}
