package command

import "github.com/geo-gaussian/bering/pkg/redact"

// RedactText removes credentials from URLs, secret query parameters and
// secret assignments before text is written to logs, errors or output files.
func RedactText(text string) string {
	return redact.Text(text)
}
