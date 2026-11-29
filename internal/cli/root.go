// Package cli is grove's cobra adapter: it parses the command line, writes
// payload to stdout and diagnostics to stderr, and owns the exit-code
// contract. It holds no worktree logic.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/akira-toriyama/grove/internal/version"
	"github.com/spf13/cobra"
)

// Code is grove's process exit-code contract. Scripts and agents branch on the
// integers, so a shipped code never changes meaning.
type Code int

const (
	CodeOK    Code = 0 // success
	CodeUsage Code = 2 // bad arguments or flags: fix the invocation, do not retry
)

// The only writers: stdout carries payload, stderr diagnostics. Tests swap them.
var (
	out    io.Writer = os.Stdout
	errOut io.Writer = os.Stderr
)

// Execute runs grove on the process arguments and returns its exit code.
func Execute() int {
	return run(os.Args[1:])
}

func run(args []string) int {
	root := newRootCmd()
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		// No command returns an error of its own, so every error here is a
		// cobra parse or dispatch failure: a usage error by contract.
		fmt.Fprintf(errOut, "grove: %v\n", err)
		return int(CodeUsage)
	}
	return int(CodeOK)
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "grove",
		Short: "Manage git worktrees and their branches",
		Long: "grove manages git worktrees and the branches checked out in them.\n\n" +
			"It has no commands yet.",
		// Why NoArgs plus a RunE: a root with no Run accepts any argument,
		// prints help and exits 0, so `grove typo` would read as success.
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version.Resolve().String(),
	}
	root.SetOut(out)
	root.SetErr(errOut)
	root.SetVersionTemplate("grove {{.Version}}\n")
	return root
}
