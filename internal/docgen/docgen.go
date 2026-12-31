// Package docgen renders the CLI reference and man pages from the command tree.
package docgen

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/geo-gaussian/bering/command"
	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

// Hooks for error-path tests.
var (
	genMarkdown = doc.GenMarkdownCustom
	genManTree  = doc.GenManTree
)

type options struct {
	markdown string
	manDir   string
	binary   string
}

// Run generates the requested documentation and returns a process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, help, err := parseOptions(args, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "bering-docgen:", err)
		return 2
	}
	if help {
		return 0
	}
	return generate(opts, stdout, stderr)
}

func parseOptions(args []string, stderr io.Writer) (options, bool, error) {
	flags := flag.NewFlagSet("bering-docgen", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var opts options
	flags.StringVar(&opts.markdown, "markdown", "docs/cli-reference.md", "path for the generated Markdown reference")
	flags.StringVar(&opts.manDir, "man-dir", "bin/man/man1", "directory for the generated man pages")
	flags.StringVar(&opts.binary, "binary", "bering", "top-level command name used in the documentation")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: bering-docgen [--markdown FILE] [--man-dir DIR] [--binary NAME]")
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return options{}, true, nil
		}
		return options{}, false, err
	}
	if flags.NArg() != 0 {
		return options{}, false, fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if opts.binary == "" {
		return options{}, false, fmt.Errorf("binary name must not be empty")
	}
	return opts, false, nil
}

func generate(opts options, stdout, stderr io.Writer) int {
	if opts.markdown != "" {
		if err := writeMarkdown(opts.markdown, opts.binary); err != nil {
			fmt.Fprintln(stderr, "bering-docgen:", err)
			return 1
		}
		fmt.Fprintln(stdout, opts.markdown)
	}
	if opts.manDir != "" {
		if err := writeManPages(opts.manDir, opts.binary); err != nil {
			fmt.Fprintln(stderr, "bering-docgen:", err)
			return 1
		}
		fmt.Fprintln(stdout, opts.manDir)
	}
	return 0
}

func newRoot(binary string) *cobra.Command {
	root := command.NewRootCommand(nil)
	root.Use = binary
	root.DisableAutoGenTag = true
	return root
}

func writeMarkdown(path, binary string) error {
	root := newRoot(binary)
	var out strings.Builder
	out.WriteString("# 📚 CLI Reference\n\n")
	if err := genMarkdown(root, &out, anchorLink); err != nil {
		return err
	}
	if err := writeMarkdownCommands(root, &out); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(out.String()), 0o644)
}

func writeMarkdownCommands(parent *cobra.Command, out *strings.Builder) error {
	for _, sub := range parent.Commands() {
		out.WriteString("\n---\n\n")
		if err := genMarkdown(sub, out, anchorLink); err != nil {
			return err
		}
		if err := writeMarkdownCommands(sub, out); err != nil {
			return err
		}
	}
	return nil
}

func anchorLink(file string) string {
	name := strings.TrimSuffix(file, ".md")
	return "#" + strings.ReplaceAll(name, "_", "-")
}

func writeManPages(dir, binary string) error {
	root := newRoot(binary)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return genManTree(root, nil, dir)
}
