package docgen

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

func TestRunGeneratesMarkdownAndManPages(t *testing.T) {
	dir := t.TempDir()
	markdown := filepath.Join(dir, "docs", "cli-reference.md")
	manDir := filepath.Join(dir, "man")
	var stdout, stderr bytes.Buffer
	code := Run([]string{"--markdown", markdown, "--man-dir", manDir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run() = %d, stderr: %s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
	if !strings.Contains(stdout.String(), markdown) || !strings.Contains(stdout.String(), manDir) {
		t.Fatalf("stdout = %q, want generated paths", stdout.String())
	}
	data, err := os.ReadFile(markdown)
	if err != nil {
		t.Fatalf("read markdown: %v", err)
	}
	if !strings.Contains(string(data), "Bering manages database schemas as code") {
		t.Fatalf("markdown missing root help: %s", data)
	}
	if !strings.Contains(string(data), "bering version") {
		t.Fatalf("markdown missing version command: %s", data)
	}
	if !strings.Contains(string(data), "bering schema format") {
		t.Fatalf("markdown missing nested schema format command: %s", data)
	}
	entries, err := os.ReadDir(manDir)
	if err != nil {
		t.Fatalf("read man dir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no man pages generated")
	}
}

func TestRunSkipsEmptyOutputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--markdown", "", "--man-dir", ""}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, stderr: %s", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--help"}, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d, want 0", code)
	}
	if !strings.Contains(stderr.String(), "usage: bering-docgen") {
		t.Fatalf("stderr = %q, want usage", stderr.String())
	}
}

func TestRunRejectsInvalidOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--unknown"},
		{"extra"},
		{"--binary", ""},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(args, &stdout, &stderr); code != 2 {
			t.Fatalf("Run(%v) = %d, want 2; stderr: %s", args, code, stderr.String())
		}
		if stderr.Len() == 0 {
			t.Fatalf("Run(%v) wrote no diagnostic", args)
		}
	}
}

func TestRunMarkdownWriteFailure(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	markdown := filepath.Join(blocker, "cli-reference.md")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--markdown", markdown, "--man-dir", ""}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
}

func TestRunManDirFailure(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	manDir := filepath.Join(blocker, "man")
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--markdown", "", "--man-dir", manDir}, &stdout, &stderr); code != 1 {
		t.Fatalf("Run() = %d, want 1", code)
	}
}

func TestGenerationHookErrors(t *testing.T) {
	origMarkdown, origMan := genMarkdown, genManTree
	t.Cleanup(func() { genMarkdown, genManTree = origMarkdown, origMan })

	boom := errors.New("boom")
	genMarkdown = func(*cobra.Command, io.Writer, func(string) string) error { return boom }
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"--markdown", filepath.Join(dir, "a.md"), "--man-dir", ""}, &stdout, &stderr); code != 1 {
		t.Fatalf("markdown hook failure code = %d, want 1", code)
	}

	// First call succeeds, second call (subcommand) fails.
	calls := 0
	genMarkdown = func(cmd *cobra.Command, w io.Writer, _ func(string) string) error {
		calls++
		if calls > 1 {
			return boom
		}
		_, err := w.Write([]byte("ok\n"))
		return err
	}
	if code := Run([]string{"--markdown", filepath.Join(dir, "b.md"), "--man-dir", ""}, &stdout, &stderr); code != 1 {
		t.Fatalf("markdown subcommand hook failure code = %d, want 1", code)
	}

	// Root and first-level command succeed; the nested command fails.
	calls = 0
	genMarkdown = func(cmd *cobra.Command, w io.Writer, _ func(string) string) error {
		calls++
		if calls > 2 {
			return boom
		}
		_, err := w.Write([]byte("ok\n"))
		return err
	}
	if code := Run([]string{"--markdown", filepath.Join(dir, "c.md"), "--man-dir", ""}, &stdout, &stderr); code != 1 {
		t.Fatalf("markdown nested hook failure code = %d, want 1", code)
	}

	genManTree = func(_ *cobra.Command, _ *doc.GenManHeader, _ string) error { return boom }
	if code := Run([]string{"--markdown", "", "--man-dir", filepath.Join(dir, "man")}, &stdout, &stderr); code != 1 {
		t.Fatalf("man hook failure code = %d, want 1", code)
	}
}
