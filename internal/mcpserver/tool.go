// Package mcpserver wires the contribution fetcher into an MCP tool.
package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/husobee/contrib-mcp/internal/contrib"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Fetcher is the behavior the tool needs from the GitHub client. Narrowing it to
// an interface lets tests drive the tool with a fake fetcher.
type Fetcher interface {
	Fetch(ctx context.Context, login, from, to string) (*contrib.Result, error)
}

const toolName = "get_user_contributions"

// Register adds the get_user_contributions tool, backed by f, to the server.
func Register(s *server.MCPServer, f Fetcher) {
	tool := mcp.NewTool(
		toolName,
		mcp.WithDescription(
			"Return a GitHub user's contributions over a date range as structured "+
				"data: totals, a per-repository breakdown, and an optional daily "+
				"calendar. Facts only — no impact scoring.",
		),
		mcp.WithString("login", mcp.Required(),
			mcp.Description("GitHub username.")),
		mcp.WithString("from", mcp.Required(),
			mcp.Description("Start date, inclusive, ISO YYYY-MM-DD.")),
		mcp.WithString("to", mcp.Required(),
			mcp.Description("End date, inclusive, ISO YYYY-MM-DD.")),
		mcp.WithBoolean("includeCalendar",
			mcp.Description("Include the daily contribution calendar. Default true.")),
	)
	s.AddTool(tool, handler(f))
}

// handler returns the tool's request handler bound to a fetcher.
func handler(f Fetcher) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		login, err := req.RequireString("login")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		from, err := req.RequireString("from")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		to, err := req.RequireString("to")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		includeCalendar := req.GetBool("includeCalendar", true)

		login, err = validateInput(login, from, to)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		result, err := f.Fetch(ctx, login, from, to)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if !includeCalendar {
			result.Calendar = nil
		}

		// Text fallback carries the same JSON for clients that don't consume
		// structured content.
		fallback, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("encoding result: %v", err)), nil
		}
		return mcp.NewToolResultStructured(result, string(fallback)), nil
	}
}
