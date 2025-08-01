# MCP Moon Phase Server

A simple MCP (Model Context Protocol) server that calculates moon phases based on date and time.

## Features

- Calculates moon age (days since last new moon)
- Calculates illumination percentage (0-100%)
- Accepts specific datetime or uses current time
- Communicates via stdio using JSON-RPC format
- Provides MCP tool definitions for discovery

## Usage

Run the server:
```bash
go run main.go
```

### MCP Tool Discovery

List available tools:
```json
{"method": "tools/list", "id": 1}
```

Response:
```json
{
  "result": {
    "tools": [
      {
        "name": "moon_phase",
        "description": "Calculate the phase of the moon for a given date and time, or current time if not specified. Returns moon age in days and illumination percentage.",
        "inputSchema": {
          "type": "object",
          "properties": {
            "datetime": {
              "type": "string",
              "description": "ISO 8601 datetime string (RFC3339 format). If not provided, uses current time.",
              "format": "date-time"
            }
          },
          "additionalProperties": false
        }
      }
    ]
  },
  "id": 1
}
```

### Call Tools

Call the moon_phase tool:
```json
{"method": "tools/call", "params": {"name": "moon_phase", "arguments": {"datetime": "2024-01-01T12:00:00Z"}}, "id": 2}
```

### Direct Method Calls (Legacy)

Get current moon phase:
```json
{"method": "moon_phase", "id": 1}
```

Get moon phase for specific date:
```json
{"method": "moon_phase", "params": {"datetime": "2024-01-01T12:00:00Z"}, "id": 2}
```

### Example Response
```json
{"result": {"moon_age": 15.5, "illumination": 75}, "id": 1}
```

## Testing

Run tests:
```bash
go test -v ./...
```

## Implementation Details

- Uses Julian day calculation for accurate moon phase computation
- Lunar cycle: 29.53059 days
- DateTime format: RFC3339 (ISO 8601)
- Error codes follow JSON-RPC 2.0 specification
- Supports both MCP tool protocol and direct method calls