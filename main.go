// Command contrib-mcp is an MCP server that reports a GitHub user's
// contributions over a time range as structured data.
package main

import (
	"context"
	"log"

	"github.com/husobee/contrib-mcp/internal/github"
	"github.com/husobee/contrib-mcp/internal/mcpserver"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	ctx := context.Background()

	client, err := github.New(ctx)
	if err != nil {
		log.Fatalf("contrib-mcp: %v", err)
	}

	s := server.NewMCPServer(
		"contrib-mcp",
		"0.1.0",
	)
	mcpserver.Register(s, client)

	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("contrib-mcp: %v", err)
	}
}
