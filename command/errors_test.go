package command

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestExitError(t *testing.T) {
	if got := ExitCode(nil); got != 0 {
		t.Fatalf("ExitCode(nil) = %d, want 0", got)
	}
	if got := ExitCode(errors.New("plain")); got != 1 {
		t.Fatalf("ExitCode(plain) = %d, want 1", got)
	}
	inner := errors.New("inner")
	wrapped := fmt.Errorf("outer: %w", NewExitError(2, inner))
	if got := ExitCode(wrapped); got != 2 {
		t.Fatalf("ExitCode(wrapped) = %d, want 2", got)
	}
	var exitErr *ExitError
	if !errors.As(wrapped, &exitErr) {
		t.Fatal("errors.As failed for nested ExitError")
	}
	if exitErr.Error() != "inner" {
		t.Fatalf("ExitError.Error() = %q, want inner", exitErr.Error())
	}
	if !errors.Is(wrapped, inner) {
		t.Fatal("errors.Is did not reach wrapped cause")
	}
	if got := (&ExitError{Code: 0}).Error(); got != "exit status 0" {
		t.Fatalf("nil-cause Error() = %q", got)
	}
	if got := (&ExitError{Code: 0}).ExitCode(); got != 1 {
		t.Fatalf("zero-code ExitCode() = %d, want 1", got)
	}
	if got := (&ExitError{Code: -3}).ExitCode(); got != 1 {
		t.Fatalf("negative-code ExitCode() = %d, want 1", got)
	}
	if got := (&ExitError{Code: 0}).Unwrap(); got != nil {
		t.Fatalf("nil Unwrap() = %v", got)
	}
}

func TestExecuteUsesExitCodeAndRedaction(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Execute(nil, []string{"postgres://user:secret@host/db"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("Execute() = %d, want 1", code)
	}
	if strings.Contains(stderr.String(), "secret") {
		t.Fatalf("stderr leaked credentials: %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "<redacted>") {
		t.Fatalf("stderr missing redaction marker: %q", stderr.String())
	}
}

func TestRedactText(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "url userinfo",
			input: "connect postgres://user:pass@db.example:5432/app failed",
			want:  "connect postgres://<redacted>@db.example:5432/app failed",
		},
		{
			name:  "query secrets",
			input: "postgres://host/db?password=secret&key=abc&user=me",
			want:  "postgres://host/db?password=<redacted>&key=<redacted>&user=me",
		},
		{
			name:  "assignments",
			input: "Password: hunter2 token=abc api_key:xyz access_key=123 client_secret=q",
			want:  "Password=<redacted> token=<redacted> api_key=<redacted> access_key=<redacted> client_secret=<redacted>",
		},
		{
			name:  "plain text",
			input: "no credentials here",
			want:  "no credentials here",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := RedactText(testCase.input); got != testCase.want {
				t.Fatalf("RedactText() = %q, want %q", got, testCase.want)
			}
		})
	}
}
