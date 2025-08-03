package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"time"
)

type MCPRequest struct {
	JsonRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      any             `json:"id,omitempty"`
}

type MCPResponse struct {
	JsonRPC string    `json:"jsonrpc"`
	Result  any       `json:"result,omitempty"`
	Error   *MCPError `json:"error,omitempty"`
	ID      any       `json:"id,omitempty"`
}

type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required,omitempty"`
}

type Property struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

type ToolCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

func calculateMoonPhase(t time.Time) (float64, int) {
	// Known new moon: January 6, 2000, 18:14 UTC
	knownNewMoon := time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)

	// Lunar cycle is approximately 29.53059 days
	lunarCycle := 29.53059

	// Calculate days since known new moon
	daysSince := t.Sub(knownNewMoon).Hours() / 24

	// Calculate moon age (days into current cycle)
	moonAge := math.Mod(daysSince, lunarCycle)
	if moonAge < 0 {
		moonAge += lunarCycle
	}

	// Calculate illumination percentage
	// 0 = new moon, 14.765 = full moon, 29.53 = new moon again
	phase := moonAge / lunarCycle * 2 * math.Pi
	illumination := (1 - math.Cos(phase)) / 2
	illuminationPercent := int(math.Round(illumination * 100))

	return moonAge, illuminationPercent
}

func requireAPIKey(apiKey string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		providedKey := r.Header.Get("X-Api-Token")
		if providedKey != apiKey {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func toolsListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MCPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	tools := []Tool{
		{
			Name:        "moonphase",
			Description: "Calculate the phase of the moon for a given date and time, or current time if not specified",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"datetime": {
						Type:        "string",
						Description: "Date and time in RFC3339 format (optional, defaults to current time)",
					},
				},
			},
		},
	}

	response := MCPResponse{
		JsonRPC: "2.0",
		Result: map[string]any{
			"tools": tools,
		},
		ID: req.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func toolsCallHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MCPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var params ToolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		response := MCPResponse{
			JsonRPC: "2.0",
			Error: &MCPError{
				Code:    -32602,
				Message: "Invalid params",
			},
			ID: req.ID,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	if params.Name != "moonphase" {
		response := MCPResponse{
			JsonRPC: "2.0",
			Error: &MCPError{
				Code:    -32601,
				Message: "Tool not found",
			},
			ID: req.ID,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	// Parse datetime if provided, otherwise use current time
	var targetTime time.Time
	if datetimeStr, ok := params.Arguments["datetime"].(string); ok && datetimeStr != "" {
		var err error
		targetTime, err = time.Parse(time.RFC3339, datetimeStr)
		if err != nil {
			response := MCPResponse{
				JsonRPC: "2.0",
				Error: &MCPError{
					Code:    -32602,
					Message: "Invalid datetime format, expected RFC3339",
				},
				ID: req.ID,
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(response)
			return
		}
	} else {
		targetTime = time.Now().UTC()
	}

	moonAge, illuminationPercent := calculateMoonPhase(targetTime)

	response := MCPResponse{
		JsonRPC: "2.0",
		Result: map[string]any{
			"content": []map[string]any{
				{
					"type": "text",
					"text": fmt.Sprintf("Moon age: %.2f days, Illumination: %d%%", moonAge, illuminationPercent),
				},
			},
			"isError": false,
		},
		ID: req.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func shutdownHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req MCPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	response := MCPResponse{
		Result: map[string]any{
			"success": true,
		},
		ID: req.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	// Graceful shutdown
	go func() {
		time.Sleep(100 * time.Millisecond)
		os.Exit(0)
	}()
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Not Found: %s %s\n", r.Method, r.URL)
	http.NotFound(w, r)
}

func main() {
	apiKey := os.Getenv("MOONPHASE_API_KEY")
	if apiKey == "" {
		log.Fatal("MOONPHASE_API_KEY environment variable is required")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/mcp/tools/list", requireAPIKey(apiKey, toolsListHandler))
	mux.HandleFunc("/mcp/tools/call", requireAPIKey(apiKey, toolsCallHandler))
	mux.HandleFunc("/mcp/shutdown", requireAPIKey(apiKey, shutdownHandler))
	mux.HandleFunc("/", notFoundHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8181"
	}

	log.Printf("MCP server starting on port %s", port)
	log.Printf("API key authentication enabled")

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
