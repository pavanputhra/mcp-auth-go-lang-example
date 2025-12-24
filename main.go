package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sashabaranov/go-openai"
)

// Default MCP Server configuration from mockmcp.com demo
// These can be overridden via environment variables MCP_SERVER_URL and MCP_AUTH_TOKEN
const (
	defaultMCPServerURL = "https://app.mockmcp.com/servers/fpFnWsRviXla/mcp"
	defaultMCPAuthToken = "Bearer mcp_m2m_vR1nI9aiaqRCv8Lj6OT0XdPgmvDtccQzpv8Kdc2k6oY_96e802af942bdd84"
)

// ChatApp holds the application state
type ChatApp struct {
	openaiClient *openai.Client
	mcpSession   *mcp.ClientSession
	tools        []*mcp.Tool
	messages     []openai.ChatCompletionMessage
}

// authTransport wraps an http.RoundTripper to add authentication headers
type authTransport struct {
	base  http.RoundTripper
	token string
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", t.token)
	return t.base.RoundTrip(req)
}

// ANSI color codes for pretty terminal output
const (
	colorReset  = "\033[0m"
	colorCyan   = "\033[36m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorGray   = "\033[90m"
	colorBold   = "\033[1m"
)

func main() {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: OPENAI_API_KEY environment variable is not set")
		fmt.Println("Please set it with: export OPENAI_API_KEY=your-api-key")
		os.Exit(1)
	}

	// Get MCP server configuration from environment or use defaults
	mcpServerURL := os.Getenv("MCP_SERVER_URL")
	if mcpServerURL == "" {
		mcpServerURL = defaultMCPServerURL
	}

	mcpAuthToken := os.Getenv("MCP_AUTH_TOKEN")
	if mcpAuthToken == "" {
		mcpAuthToken = defaultMCPAuthToken
	}

	app := &ChatApp{
		openaiClient: openai.NewClient(apiKey),
		messages:     []openai.ChatCompletionMessage{},
	}

	ctx := context.Background()

	// Connect to MCP server
	if err := app.connectMCP(ctx, mcpServerURL, mcpAuthToken); err != nil {
		fmt.Printf("❌ Failed to connect to MCP server: %v\n", err)
		fmt.Println("\n💡 Tips:")
		fmt.Println("   - Get a fresh token from https://www.mockmcp.com/demo")
		fmt.Println("   - Set MCP_SERVER_URL and MCP_AUTH_TOKEN environment variables")
		fmt.Println("   - The token format should be: Bearer <your-token>")
		os.Exit(1)
	}
	defer app.mcpSession.Close()

	// Print welcome message
	printWelcome(app.tools)

	// Start chat loop
	app.chatLoop(ctx)
}

func (app *ChatApp) connectMCP(ctx context.Context, serverURL, authToken string) error {
	fmt.Printf("%s🔌 Connecting to MCP server...%s\n", colorGray, colorReset)
	fmt.Printf("%s   URL: %s%s\n", colorGray, serverURL, colorReset)

	// Create MCP client
	client := mcp.NewClient(&mcp.Implementation{
		Name:    "mcp-chat-cli",
		Version: "1.0.0",
	}, nil)

	// Create HTTP client with authorization
	httpClient := &http.Client{
		Transport: &authTransport{
			base:  http.DefaultTransport,
			token: authToken,
		},
	}

	// Create streamable HTTP transport
	transport := &mcp.StreamableClientTransport{
		Endpoint:   serverURL,
		HTTPClient: httpClient,
	}

	// Connect to the server
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	app.mcpSession = session

	// List available tools
	toolsResult, err := session.ListTools(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to list tools: %w", err)
	}

	app.tools = toolsResult.Tools
	fmt.Printf("%s✅ Connected! Found %d tool(s)%s\n", colorGreen, len(app.tools), colorReset)

	return nil
}

func printWelcome(tools []*mcp.Tool) {
	fmt.Println()
	fmt.Printf("%s%s╔════════════════════════════════════════════════════════════╗%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s║           🤖 MCP Chat CLI with OpenAI                      ║%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s╚════════════════════════════════════════════════════════════╝%s\n", colorBold, colorCyan, colorReset)
	fmt.Println()

	if len(tools) > 0 {
		fmt.Printf("%s📦 Available MCP Tools:%s\n", colorYellow, colorReset)
		for _, tool := range tools {
			fmt.Printf("   %s• %s%s: %s\n", colorBlue, tool.Name, colorReset, tool.Description)
		}
		fmt.Println()
	}

	fmt.Printf("%sType your message and press Enter. Type 'quit' or 'exit' to leave.%s\n", colorGray, colorReset)
	fmt.Println()
}

func (app *ChatApp) chatLoop(ctx context.Context) {
	reader := bufio.NewReader(os.Stdin)

	// System prompt that includes tool information
	systemPrompt := "You are a helpful assistant. You have access to MCP tools that can provide real-time information. When a user asks about service status or anything the tools can help with, use the appropriate tool to get the information. Always be helpful and provide clear responses."

	app.messages = append(app.messages, openai.ChatCompletionMessage{
		Role:    openai.ChatMessageRoleSystem,
		Content: systemPrompt,
	})

	for {
		fmt.Printf("%s%sYou: %s", colorBold, colorGreen, colorReset)
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("\n❌ Error reading input: %v\n", err)
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if input == "quit" || input == "exit" {
			fmt.Println("\n👋 Goodbye!")
			break
		}

		// Add user message to history
		app.messages = append(app.messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleUser,
			Content: input,
		})

		// Get response from OpenAI with tool support
		response, err := app.getResponse(ctx)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("\n%s%sAssistant: %s%s\n\n", colorBold, colorCyan, colorReset, response)

		// Add assistant response to history
		app.messages = append(app.messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleAssistant,
			Content: response,
		})
	}
}

func (app *ChatApp) getResponse(ctx context.Context) (string, error) {
	// Convert MCP tools to OpenAI tool format
	openaiTools := app.convertMCPToolsToOpenAI()

	// Create chat completion request
	req := openai.ChatCompletionRequest{
		Model:    openai.GPT4oMini,
		Messages: app.messages,
		Tools:    openaiTools,
	}

	// Call OpenAI API
	resp, err := app.openaiClient.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("OpenAI API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI")
	}

	choice := resp.Choices[0]

	// Check if the model wants to use tools
	if len(choice.Message.ToolCalls) > 0 {
		return app.handleToolCalls(ctx, choice.Message)
	}

	return choice.Message.Content, nil
}

func (app *ChatApp) convertMCPToolsToOpenAI() []openai.Tool {
	var tools []openai.Tool

	for _, mcpTool := range app.tools {
		// Convert the input schema to a map
		var params map[string]interface{}
		if mcpTool.InputSchema != nil {
			// The InputSchema is already a json.RawMessage or similar structure
			schemaBytes, err := json.Marshal(mcpTool.InputSchema)
			if err == nil {
				json.Unmarshal(schemaBytes, &params)
			}
		}

		if params == nil {
			params = map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
			}
		}

		tool := openai.Tool{
			Type: openai.ToolTypeFunction,
			Function: &openai.FunctionDefinition{
				Name:        mcpTool.Name,
				Description: mcpTool.Description,
				Parameters:  params,
			},
		}
		tools = append(tools, tool)
	}

	return tools
}

func (app *ChatApp) handleToolCalls(ctx context.Context, message openai.ChatCompletionMessage) (string, error) {
	// Add the assistant's message with tool calls to history
	app.messages = append(app.messages, message)

	// Process each tool call
	for _, toolCall := range message.ToolCalls {
		fmt.Printf("\n%s🔧 Using tool: %s%s\n", colorYellow, toolCall.Function.Name, colorReset)

		// Parse the arguments
		var args map[string]interface{}
		if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
			args = map[string]interface{}{}
		}

		// Call the MCP tool
		result, err := app.callMCPTool(ctx, toolCall.Function.Name, args)
		if err != nil {
			result = fmt.Sprintf("Error calling tool: %v", err)
		}

		fmt.Printf("%s   Tool result: %s%s\n", colorGray, result, colorReset)

		// Add tool result to messages
		app.messages = append(app.messages, openai.ChatCompletionMessage{
			Role:       openai.ChatMessageRoleTool,
			Content:    result,
			ToolCallID: toolCall.ID,
		})
	}

	// Get a new response from OpenAI with the tool results
	req := openai.ChatCompletionRequest{
		Model:    openai.GPT4oMini,
		Messages: app.messages,
		Tools:    app.convertMCPToolsToOpenAI(),
	}

	resp, err := app.openaiClient.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", fmt.Errorf("OpenAI API error after tool call: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI after tool call")
	}

	// Handle nested tool calls (recursive)
	if len(resp.Choices[0].Message.ToolCalls) > 0 {
		return app.handleToolCalls(ctx, resp.Choices[0].Message)
	}

	return resp.Choices[0].Message.Content, nil
}

func (app *ChatApp) callMCPTool(ctx context.Context, name string, args map[string]interface{}) (string, error) {
	params := &mcp.CallToolParams{
		Name:      name,
		Arguments: args,
	}

	result, err := app.mcpSession.CallTool(ctx, params)
	if err != nil {
		return "", err
	}

	if result.IsError {
		return "Tool returned an error", nil
	}

	// Extract text content from the result
	var resultText strings.Builder
	for _, content := range result.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			resultText.WriteString(textContent.Text)
		}
	}

	if resultText.Len() == 0 {
		// Try to marshal the entire result as JSON
		jsonBytes, err := json.Marshal(result.Content)
		if err != nil {
			return "Tool returned no readable content", nil
		}
		return string(jsonBytes), nil
	}

	return resultText.String(), nil
}
