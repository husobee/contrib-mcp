package mcpserver

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// dayLayout is the ISO calendar-date format the tool accepts for from/to.
const dayLayout = "2006-01-02"

// loginPattern matches a plausible GitHub username: alphanumeric plus hyphens,
// starting alphanumeric, up to 39 characters. It catches obviously bad input
// (spaces, slashes, empty) before spending an API call; GitHub is the final
// authority on whether the account exists.
var loginPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$`)

// validateInput checks tool arguments before any network call and returns a
// clear, user-facing error on the first problem. It returns the trimmed login.
func validateInput(login, from, to string) (string, error) {
	login = strings.TrimSpace(login)
	if login == "" {
		return "", fmt.Errorf("login is required")
	}
	if !loginPattern.MatchString(login) {
		return "", fmt.Errorf("invalid GitHub username %q", login)
	}

	fromT, err := time.Parse(dayLayout, from)
	if err != nil {
		return "", fmt.Errorf("invalid from date %q: expected YYYY-MM-DD", from)
	}
	toT, err := time.Parse(dayLayout, to)
	if err != nil {
		return "", fmt.Errorf("invalid to date %q: expected YYYY-MM-DD", to)
	}
	if toT.Before(fromT) {
		return "", fmt.Errorf("to date %q is before from date %q", to, from)
	}

	return login, nil
}
