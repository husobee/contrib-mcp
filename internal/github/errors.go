package github

import (
	"fmt"
	"strings"
)

// classifyQueryError turns a raw githubv4 error into a clearer, user-facing one
// for the common failure modes, falling back to a wrapped generic message.
// It matches on message text because githubv4 surfaces GraphQL and HTTP errors
// as plain errors without typed variants.
func classifyQueryError(login string, err error) error {
	msg := err.Error()
	lower := strings.ToLower(msg)

	switch {
	case strings.Contains(msg, "Could not resolve to a User"):
		return fmt.Errorf("GitHub user %q not found", login)
	case strings.Contains(lower, "bad credentials") || strings.Contains(msg, "401"):
		return fmt.Errorf("GitHub authentication failed; check GITHUB_TOKEN: %w", err)
	case strings.Contains(lower, "rate limit") || strings.Contains(msg, "403"):
		return fmt.Errorf("GitHub rate limit reached or access denied: %w", err)
	default:
		return fmt.Errorf("querying contributions for %q: %w", login, err)
	}
}
