# Project specification

## Definitions

- MCP: Model Context Protocol, a protocol for LLMs to call tools for performing specific actions.


## Goal

Create a simple MCP server in Go.

## Requirements

1. The codes serves for learning and demo purposes, so keep it as simple and concise as possible.
2. The MCP server shall communicate via http.
3. The MCP server shall provide a method "moonphase" that calculates the phase of the moon based on a received date and time, or if the date and time is empty, based on the current date and time.
4. The MCP server shall answer a tool call with two values: The moon age and the illumination percentage (as an integer between 0 and 100).
5. The HTTP endpoints shall be secured by an API key. The API key shall be read from the environment.

## Steps

1. Write a function that takes a `time.Time` value and calculates the phase of the moon for this time. The function returns the moon age and the illumination percentage between 0 and 100. 
2. Write an HTTP server that listens on port 8181. 
3. Write HTTP handlers that handle the MCP protocol's methods: `tools/list` and `tools/call`. Require an API key as X-Api-Token header.
4. Write a handler to manage shutdown if the MCP client requests it.
5. Create a tool definition for the MCP server in `crush.json`. 
6. Write unit tests for any unit-testable function.

## About the MCP server

### General 

The MCP server shall communicate over HTTP. It shall listen on the port 8181. 

A handler for the route `/mcp` handles all requests. The server shall respond with a 404 to equests to all other routes.

​
### Messages

All messages between MCP clients and servers MUST follow the JSON-RPC 2.0 specification. The protocol defines these types of messages:
​
#### Requests

Requests are sent from the client to the server or vice versa, to initiate an operation.

The JSON-RPC schema:

```json
{
  jsonrpc: "2.0";
  id: string | number;
  method: string;
  params?: {
    [key: string]: unknown;
  };
}
```

Requests MUST include a string or integer ID.
Unlike base JSON-RPC, the ID MUST NOT be null.
The request ID MUST NOT have been previously used by the requestor within the same session.

The handler must implement the `tools/list` and `tools/call` methods. 

For `tools/list`, it must return the available tools 


​
#### Responses

Responses are sent in reply to requests, containing the result or error of the operation.

```json
{
  jsonrpc: "2.0";
  id: string | number;
  result?: {
    [key: string]: unknown;
  }
  error?: {
    code: number;
    message: string;
    data?: unknown;
  }
}
```

Responses MUST include the same ID as the request they correspond to.
Responses are further sub-categorized as either successful results or errors. Either a result or an error MUST be set. A response MUST NOT set both.
Results MAY follow any JSON object structure, while errors MUST include an error code and message at minimum.
Error codes MUST be integers.


## Tools - Model Context Protocol

### Listing Tools

To discover available tools, clients send a `tools/list` request. This operation supports [pagination](https://modelcontextprotocol.io/specification/2025-06-18/server/utilities/pagination). 

**Request:**

```css
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/list",
  "params": {
    "cursor": "optional-cursor-value"
  }
}
```

**Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "tools": [
      {
        "name": "get_weather",
        "title": "Weather Information Provider",
        "description": "Get current weather information for a location",
        "inputSchema": {
          "type": "object",
          "properties": {
            "location": {
              "type": "string",
              "description": "City name or zip code"
            }
          },
          "required": ["location"]
        }
      }
    ],
    "nextCursor": "next-page-cursor"
  }
}
```


# Tools - Model Context Protocol

### Calling Tools

To invoke a tool, clients send a `tools/call` request: 

**Request:**

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "get_weather",
    "arguments": {
      "location": "New York"
    }
  }
}
```

**Response:**

```swift
{
  "jsonrpc": "2.0",
  "id": 2,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "Current weather in New York:\nTemperature: 72°F\nConditions: Partly cloudy"
      }
    ],
    "isError": false
  }
}
```


## Security

Requests must include an `X-Api-Token` header. The token is set via env var MOONPHASE_API_KEY. 

## MCP configuration files

Some MCP clients use MCP configuration files for adding MCP servers.

### Crush MCP configuration file format

Example

```json
{
  "$schema": "https://charm.land/crush.json",
  "mcp": {
    "filesystem": {
      "type": "stdio",
      "command": "node",
      "args": ["/path/to/mcp-server.js"],
      "env": {
        "NODE_ENV": "production"
      }
    },
    "github": {
      "type": "http",
      "url": "https://example.com/mcp/",
      "headers": {
        "Authorization": "$(echo Bearer $EXAMPLE_MCP_TOKEN)"
      }
    },
    "streaming-service": {
      "type": "sse",
      "url": "https://example.com/mcp/sse",
      "headers": {
        "API-Key": "$(echo $API_KEY)"
      }
    }
  }
}
```