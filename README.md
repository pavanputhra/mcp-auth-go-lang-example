# MCP Chat CLI

A command-line chat interface in Go that uses OpenAI's GPT models with Model Context Protocol (MCP) tool integration. Built using the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

## Features

- 🤖 Interactive CLI chat with OpenAI GPT-4o-mini
- 🔧 MCP tool integration for real-time data access
- 🎨 Colorful terminal output
- 💬 Conversation history support
- 🔄 Automatic tool calling when needed

## Prerequisites

- Go 1.23 or later
- OpenAI API key
- MCP server credentials (e.g., from [MockMCP](https://www.mockmcp.com/demo))

## Installation

```bash
# Clone or navigate to the project directory
cd mcp-go-lang

# Install dependencies
go mod download

# Build the application
go build -o mcp-chat .
```

## Configuration

### Required Environment Variables

| Variable | Description |
|----------|-------------|
| `OPENAI_API_KEY` | Your OpenAI API key |

### Optional Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `MCP_SERVER_URL` | MCP server endpoint URL | MockMCP demo server |
| `MCP_AUTH_TOKEN` | MCP server auth token (include `Bearer ` prefix) | Demo token |

## Usage

### Using MockMCP Demo Server

1. Visit [https://www.mockmcp.com/demo](https://www.mockmcp.com/demo) to get fresh credentials
2. Copy the URL and Auth Token from the demo page
3. Run:

```bash
export OPENAI_API_KEY=your-openai-api-key
export MCP_SERVER_URL="https://app.mockmcp.com/servers/YOUR_SERVER_ID/mcp"
export MCP_AUTH_TOKEN="Bearer your-token-here"

./mcp-chat
```

### Using Any MCP Server

You can use any MCP server that supports the streamable HTTP transport:

```bash
export OPENAI_API_KEY=your-openai-api-key
export MCP_SERVER_URL="https://your-mcp-server.com/mcp"
export MCP_AUTH_TOKEN="Bearer your-auth-token"

./mcp-chat
```

## Example Session

```
🔌 Connecting to MCP server...
   URL: https://app.mockmcp.com/servers/fpFnWsRviXla/mcp
✅ Connected! Found 1 tool(s)

╔════════════════════════════════════════════════════════════╗
║           🤖 MCP Chat CLI with OpenAI                      ║
╚════════════════════════════════════════════════════════════╝

📦 Available MCP Tools:
   • get-status: Returns the real-time status of mockmcp.com

Type your message and press Enter. Type 'quit' or 'exit' to leave.

You: What is the current status of mockmcp.com?

🔧 Using tool: get-status
   Tool result: {"status": "operational", "uptime": "99.9%"}