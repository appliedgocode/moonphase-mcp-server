# Project specification

## Definitions

- MCP: Model Context Protocol, a protocol for LLMs to call tools for performing specific actions.


## Goal

Create a simple MCP server in Go.

## Requirements

1. The codes serves for learning and demo purposes, so keep it as simple and concise as possible.
2. The MCP server shall communicate via http.
3. The MCP server shall calculate the phase of the moon based on a received date and time, or if the date and time is empty, based on the current date and time.
4. The MCP server shall return two values: The moon age and the illumination percentage (as an integer between 0 and 100).
5. The HTTP endpoints shall be secured by an API key. The API key shall be read from the environment.

## Steps

1. Write a function that takes a `time.Time` value and calculates the phase of the moon for this time. The function returns the moon age and the illumination percentage between 0 and 100. 
2. Write an HTTP server that listens on port 8181. 
3. Write HTTP handlers that handle the MCP protocol's methods: `tools/list` and `tools/call`. Require an API key as X-Api-Token header.
4. Write a handler to manage shutdown if the MCP client requests it.
5. Create a tool definition for the MCP server in ``crush.json`. 
