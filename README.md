# Moon Phase MCP Server

A simple Model Context Protocol (MCP) server that calculates moon phases based on date and time.

## Features

- Calculates moon phase for any given date/time
- Uses current date/time if none provided
- Communicates via stdio using JSON-RPC 2.0
- Returns illumination percentage (0.0 to 1.0)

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
    "illumination": 0.23
  }
}
```

## Testing

```bash
go test -v
```

## Illumination Values

- **0.0**: New Moon (no illumination)
- **0.5**: Full Moon (maximum illumination)
- **Values between 0-0.5**: Waxing phases
- **Values between 0.5-1.0**: Waning phases