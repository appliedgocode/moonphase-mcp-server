# Moon Phase MCP Server

A simple Model Context Protocol (MCP) server that calculates moon phases based on date and time.

## Features

- Calculates moon phase for any given date/time
- Uses current date/time if none provided
- Communicates via stdio using JSON-RPC 2.0
- Returns phase name and illumination percentage

## Usage

### Build and Run

```bash
go build -o moon-phase-server
echo '{"jsonrpc":"2.0","id":1,"method":"moon_phase"}' | ./moon-phase-server
```

### API

The server accepts JSON-RPC 2.0 requests via stdin and responds via stdout.

#### Method: `moon_phase`

**Parameters:**
- `datetime` (optional): RFC3339 formatted datetime string

**Example Requests:**

```json
{"jsonrpc":"2.0","id":1,"method":"moon_phase"}
```

```json
{"jsonrpc":"2.0","id":2,"method":"moon_phase","params":{"datetime":"2024-01-01T12:00:00Z"}}
```

**Example Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "phase": "Waning Crescent",
    "illumination": 0.23,
    "datetime": "2024-01-01T12:00:00Z"
  }
}
```

## Testing

```bash
go test -v
```

## Moon Phases

- **New Moon**: 0% illumination
- **Waxing Crescent**: 0-50% illumination, increasing
- **Full Moon**: ~50% illumination
- **Waning Crescent**: 50-0% illumination, decreasing