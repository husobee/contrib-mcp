// Command contrib-mcp is an MCP server that reports a GitHub user's
// contributions over a time range as structured data.
package main

import (
	"log"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer(
		"contrib-mcp",
		"0.1.0",
	)

	// Tools are registered in later commits.

	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("contrib-mcp: %v", err)
	}
}
