package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/altair823/pago/internal/version"
)

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if err := ctx.Err(); err != nil {
		return 1
	}
	if args[0] == "version" {
		stdout.Write([]byte(getVersions()))
	} else {
		stdout.Write([]byte(getMainHelp()))
	}
	return 0
}

func getMainHelp() string {
	return string(`Pago is a portfolio-aware Markdown static site generator.

Usage:
  pago <command>

Commands:
  init
  build
  serve
  check
  new
  version
  `)
}

func getVersions() string {
	return fmt.Sprintf(`Pago %s
commit: %s
date: %s
`, version.GetVersion(), version.GetCommit(), version.GetDate())
}