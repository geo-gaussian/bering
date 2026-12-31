// Package redact removes credentials and secret values from diagnostic text.
package redact

import "regexp"

var (
	urlUserinfoPattern = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://)[^/@\s]+@`)
	secretQueryPattern = regexp.MustCompile(
		`(?i)([?&](?:token|password|passwd|secret|key|access_token|api_key)=)` +
			`[^&\s]+`,
	)
	secretPairPattern = regexp.MustCompile(
		`(?i)\b(password|passwd|token|secret|api[_-]?key|access[_-]?key|` +
			`client[_-]?secret)\s*[=:]\s*[^\s,;&]+`,
	)
)

// Text removes credentials from URLs, secret query parameters and secret
// assignments before text is written to logs, diagnostics or output files.
func Text(text string) string {
	redacted := urlUserinfoPattern.ReplaceAllString(text, `${1}<redacted>@`)
	redacted = secretQueryPattern.ReplaceAllString(redacted, `${1}<redacted>`)
	redacted = secretPairPattern.ReplaceAllString(redacted, `${1}=<redacted>`)
	return redacted
}
