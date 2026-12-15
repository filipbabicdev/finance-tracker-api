// Package mcpserver exposes the finance tracker to MCP clients such as Claude.
package mcpserver

import (
	"context"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	serverName    = "finance-tracker"
	serverVersion = "0.1.0"
)

type pingOutput struct {
	Status  string `json:"status" jsonschema:"ok when the server is reachable"`
	Version string `json:"version" jsonschema:"version of the MCP server"`
}

// New builds the MCP server. Finance tools are registered here as they land.
func New() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: serverName, Version: serverVersion}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "ping",
		Description: "Check that the finance tracker server is reachable.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, ping)

	return s
}

func ping(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, pingOutput, error) {
	return nil, pingOutput{Status: "ok", Version: serverVersion}, nil
}

// Handler serves s over streamable HTTP. It is stateless so that a deploy or
// restart does not invalidate sessions held by connected clients.
func Handler(s *mcp.Server) http.Handler {
	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return s },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
}
