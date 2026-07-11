package mcpserver

import (
	"context"
	"errors"
	"testing"

	"github.com/husobee/contrib-mcp/internal/contrib"
	"github.com/mark3labs/mcp-go/mcp"
)

func TestValidateInput(t *testing.T) {
	tests := []struct {
		name      string
		login     string
		from      string
		to        string
		wantErr   bool
		wantLogin string
	}{
		{name: "valid, trims login", login: "  octocat ", from: "2025-01-01", to: "2025-12-31", wantLogin: "octocat"},
		{name: "empty login", login: "   ", from: "2025-01-01", to: "2025-12-31", wantErr: true},
		{name: "bad username", login: "bad name!", from: "2025-01-01", to: "2025-12-31", wantErr: true},
		{name: "bad from", login: "octocat", from: "01/01/2025", to: "2025-12-31", wantErr: true},
		{name: "bad to", login: "octocat", from: "2025-01-01", to: "nope", wantErr: true},
		{name: "reversed range", login: "octocat", from: "2025-12-31", to: "2025-01-01", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			login, err := validateInput(tt.login, tt.from, tt.to)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if login != tt.wantLogin {
				t.Errorf("login = %q, want %q", login, tt.wantLogin)
			}
		})
	}
}

// fakeFetcher records its call and returns a canned result or error.
type fakeFetcher struct {
	result   *contrib.Result
	err      error
	gotLogin string
}

func (f *fakeFetcher) Fetch(_ context.Context, login, _, _ string) (*contrib.Result, error) {
	f.gotLogin = login
	return f.result, f.err
}

func callTool(args map[string]any) mcp.CallToolRequest {
	var req mcp.CallToolRequest
	req.Params.Name = toolName
	req.Params.Arguments = args
	return req
}

func TestHandlerSuccess(t *testing.T) {
	fake := &fakeFetcher{result: &contrib.Result{
		User:     contrib.User{Login: "octocat"},
		Calendar: []contrib.CalendarDay{{Date: "2025-01-01", Count: 1}},
	}}
	h := handler(fake)

	res, err := h(context.Background(), callTool(map[string]any{
		"login": " octocat ", "from": "2025-01-01", "to": "2025-12-31",
	}))
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected tool error: %+v", res.Content)
	}
	if fake.gotLogin != "octocat" {
		t.Errorf("fetcher received login %q, want trimmed 'octocat'", fake.gotLogin)
	}
	out, ok := res.StructuredContent.(*contrib.Result)
	if !ok {
		t.Fatalf("StructuredContent is %T, want *contrib.Result", res.StructuredContent)
	}
	if len(out.Calendar) != 1 {
		t.Errorf("calendar should be present by default, got %+v", out.Calendar)
	}
}

func TestHandlerDropsCalendar(t *testing.T) {
	fake := &fakeFetcher{result: &contrib.Result{
		Calendar: []contrib.CalendarDay{{Date: "2025-01-01", Count: 1}},
	}}
	res, err := handler(fake)(context.Background(), callTool(map[string]any{
		"login": "octocat", "from": "2025-01-01", "to": "2025-12-31",
		"includeCalendar": false,
	}))
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	out := res.StructuredContent.(*contrib.Result)
	if out.Calendar != nil {
		t.Errorf("calendar should be dropped when includeCalendar=false, got %+v", out.Calendar)
	}
}

func TestHandlerValidationError(t *testing.T) {
	fake := &fakeFetcher{result: &contrib.Result{}}
	res, err := handler(fake)(context.Background(), callTool(map[string]any{
		"login": "octocat", "from": "nope", "to": "2025-12-31",
	}))
	if err != nil {
		t.Fatalf("handler returned transport error: %v", err)
	}
	if !res.IsError {
		t.Error("expected tool error result for bad date")
	}
	if fake.gotLogin != "" {
		t.Error("fetcher should not be called when validation fails")
	}
}

func TestHandlerFetchError(t *testing.T) {
	fake := &fakeFetcher{err: errors.New("GitHub user \"ghost\" not found")}
	res, err := handler(fake)(context.Background(), callTool(map[string]any{
		"login": "ghost", "from": "2025-01-01", "to": "2025-12-31",
	}))
	if err != nil {
		t.Fatalf("handler returned transport error: %v", err)
	}
	if !res.IsError {
		t.Error("expected tool error result when fetch fails")
	}
}
