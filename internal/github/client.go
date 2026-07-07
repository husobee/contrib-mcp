// Package github wraps the GitHub GraphQL v4 API for fetching a user's
// contribution data. It owns authentication and transport; query and mapping
// logic lands in later commits.
package github

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

// tokenEnv is the environment variable holding the GitHub personal access token.
const tokenEnv = "GITHUB_TOKEN"

// Client is an authenticated GitHub GraphQL client.
type Client struct {
	gql *githubv4.Client
}

// New builds a Client from a personal access token read from GITHUB_TOKEN.
// It returns an error if the token is not set, since even public contribution
// data requires authentication on the GraphQL API.
func New(ctx context.Context) (*Client, error) {
	token := os.Getenv(tokenEnv)
	if token == "" {
		return nil, fmt.Errorf("%s is not set: a GitHub personal access token is required", tokenEnv)
	}
	return NewWithToken(ctx, token), nil
}

// NewWithToken builds a Client from an explicit token. Useful for tests and for
// callers that source the token themselves.
func NewWithToken(ctx context.Context, token string) *Client {
	httpClient := oauth2.NewClient(ctx, oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	))
	return newClient(githubv4.NewClient(httpClient))
}

// newClient wraps an existing githubv4 client. It keeps construction in one
// place so tests can inject a client backed by a custom http.Client.
func newClient(gql *githubv4.Client) *Client {
	return &Client{gql: gql}
}

// NewWithHTTPClient builds a Client over a caller-supplied http.Client. This is
// the seam tests use to point githubv4 at a mock GraphQL endpoint.
func NewWithHTTPClient(httpClient *http.Client) *Client {
	return newClient(githubv4.NewClient(httpClient))
}
