// Command grove manages git worktrees and their branches. All logic lives in
// internal/; main only hands the CLI's exit code to the process.
package main

import (
	"os"

	"github.com/akira-toriyama/grove/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
