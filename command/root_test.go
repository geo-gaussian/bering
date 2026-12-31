package command

import (
	"bytes"
	"strings"
	"testing"
)

func TestExecuteNoArgumentsShowsHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Execute(nil, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(nil, ) = %d, want 0; stderr: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Bering manages database schemas as code") {
		t.Fatalf("stdout missing help text: %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestExecuteVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Execute(nil, []string{"version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Execute(nil, ) = %d, want 0; stderr: %s", code, stderr.String())
	}
	want := "bering dev\ncommit: none\nbuilt: unknown\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestExecuteUnknownCommandReturnsError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Execute(nil, []string{"missing"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(nil, ) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), `unknown command "missing"`) {
		t.Fatalf("stderr = %q, want unknown command error", stderr.String())
	}
}

func TestExecuteVersionRejectsArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Execute(nil, []string{"version", "extra"}, &stdout, &stderr); code != 1 {
		t.Fatalf("Execute(nil, ) = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "unknown command") && !strings.Contains(stderr.String(), "accepts 0 arg") {
		t.Fatalf("stderr = %q, want argument error", stderr.String())
	}
}
