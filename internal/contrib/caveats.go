package contrib

// StandardCaveats returns the honest disclaimers that accompany every result.
// They describe what GitHub's numbers do and don't include, so a downstream
// consumer never over-reads them. Kept in one place so a single window and a
// merged multi-window result carry identical wording.
func StandardCaveats() []string {
	return []string{
		"Counts follow GitHub's contribution-graph rules: excludes commits to non-default branches, forks, and commits whose author email is not linked to the account.",
		"restrictedPrivate is an opaque count of contributions to private repos this token cannot see; no per-repo detail is available for them.",
		"calendarTotal is GitHub's canonical figure and may differ from the sum of type counts.",
		"Date boundaries use GitHub's default timezone handling; no timezone normalization is applied (known simplification).",
	}
}
