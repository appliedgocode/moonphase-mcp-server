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

type JSONRPCRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      any           `json:"id"`
	Result  any           `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type Tool struct {
	Name        string      `json:"name"`
	Title       string      `json:"title"`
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

type ToolsListResult struct {
	Tools []Tool `json:"tools"`
}

type ToolCallResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type MoonPhase struct {
	Age          float64 `json:"age"`
	Illumination int     `json:"illumination"`
}

func calculateMoonPhase(t time.Time) MoonPhase {
	// Known new moon: January 6, 2000, 18:14 UTC
	knownNewMoon := time.Date(2000, 1, 6, 18, 14, 0, 0, time.UTC)

	// Lunar cycle is approximately 29.53059 days
	lunarCycle := 29.53059

	// Calculate days since known new moon
	daysSince := t.Sub(knownNewMoon).Hours() / 24.0

	// Calculate current position in lunar cycle
	cyclePosition := math.Mod(daysSince, lunarCycle)
	if cyclePosition < 0 {
		cyclePosition += lunarCycle
	}

	// Calculate illumination percentage
	// 0 = new moon, 14.765 = full moon, 29.53 = new moon again
	phase := (cyclePosition / lunarCycle) * 2 * math.Pi
	illumination := int(math.Round((1 - math.Cos(phase)) / 2 * 100))

	return MoonPhase{
		Age:          cyclePosition,
		Illumination: illumination,
	}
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

func mcpResult(id any, result any) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
}

func mcpError(id any, code int, message string) JSONRPCResponse {
	return JSONRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error: &JSONRPCError{
			Code:    code,
			Message: message,
		},
	}
}

func mcpHandler(w http.ResponseWriter, r *http.Request) {

	var req JSONRPCRequest
	var response JSONRPCResponse

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("JSON parse error")
		json.NewEncoder(w).Encode(mcpError(nil, -32700, "Parse error"))
		return
	}

	if req.JSONRPC != "2.0" {
		log.Println("Invalid JSON-RPC version")
		json.NewEncoder(w).Encode(mcpError(req.ID, -32600, "Invalid JSON-RPC version"))
		return
	}

	switch req.Method {
	case "initialize":
		log.Println("initialize")
		response = handleInitialize(req)
	case "notifications/initialized":
		log.Println("Client initialized")
		// don't respond to notifications
		return
	case "tools/list":
		log.Println("tools/list")
		response = handleToolsList(req)
	case "tools/call":
		log.Println("tools/call")
		response = handleToolsCall(req)
	default:
		log.Println("Method", req.Method, "not found")
		response = mcpError(req.ID, -32601, "Method not found: "+req.Method)
	}

	json.NewEncoder(w).Encode(response)
}

func handleInitialize(req JSONRPCRequest) JSONRPCResponse {
	result := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]any{
			"tools": map[string]any{},
		},
		"serverInfo": map[string]any{
			"name":    "moonphase-mcp-server",
			"version": "1.0.0",
		},
	}
	return mcpResult(req.ID, result)
}

func handleToolsList(req JSONRPCRequest) JSONRPCResponse {
	tools := []Tool{
		{
			Name:        "moonphase",
			Title:       "Moon Phase Calculator",
			Description: "Calculate the phase of the moon for a given date and time",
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

	result := ToolsListResult{Tools: tools}
	return mcpResult(req.ID, result)
}

func handleToolsCall(req JSONRPCRequest) JSONRPCResponse {
	name, ok := req.Params["name"].(string)
	if !ok {
		log.Println("Invalid params: missing tool name")
		return mcpError(req.ID, -32602, "Invalid params: missing tool name")
	}

	if name != "moonphase" {
		log.Println("Unknown tool:", name)
		return mcpError(req.ID, -32602, "Unknown tool")
	}

	arguments, _ := req.Params["arguments"].(map[string]any)

	var targetTime time.Time
	if datetimeStr, ok := arguments["datetime"].(string); ok && datetimeStr != "" {
		var err error
		targetTime, err = time.Parse(time.RFC3339, datetimeStr)
		if err != nil {
			log.Println("Invalid datetime format:", datetimeStr)
			return mcpError(req.ID, -32602, "Invalid datetime format, use RFC3339")
		}
	} else {
		targetTime = time.Now()
	}

	log.Println("Calculating moon phase for", targetTime)
	moonPhase := calculateMoonPhase(targetTime)

	text := fmt.Sprintf("Moon phase for %s:\nAge: %.1f days\nIllumination: %d%%",
		targetTime.Format("2006-01-02 15:04:05 MST"),
		moonPhase.Age,
		moonPhase.Illumination)

	result := ToolCallResult{
		Content: []Content{
			{
				Type: "text",
				Text: text,
			},
		},
		IsError: false,
	}

	return mcpResult(req.ID, result)
}

func main() {
	apiKey := os.Getenv("MOONPHASE_API_KEY")
	if apiKey == "" {
		log.Fatalln("MOONPHASE_API_KEY not set")
	}
	http.HandleFunc("POST /mcp", requireAPIKey(apiKey, mcpHandler))

	// Return 404 for all other routes and verbs
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
		}
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	port := "8181"
	log.Printf("MCP server starting on port %s", port)
	log.Fatalln(http.ListenAndServe(":"+port, nil))
}
