package main

import (
    "context"
    "os"

    "github.com/altair823/pago/internal/cli"
)

func main() {
    os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}