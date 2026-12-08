package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/mashiike/acrun"
)

func main() {
	if err := run(); err != nil {
		os.Exit(reportError(os.Stderr, err))
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var cli acrun.CLI
	return cli.Run(ctx)
}

// reportError writes err to w unless err is an acrun.ExitError without a
// cause, and returns the exit code for err: the code of an acrun.ExitError,
// otherwise 1.
func reportError(w io.Writer, err error) int {
	var exitErr *acrun.ExitError
	if !errors.As(err, &exitErr) {
		fmt.Fprintf(w, "error: %v\n", err)
		return 1
	}
	if exitErr.Err != nil {
		fmt.Fprintf(w, "error: %v\n", err)
	}
	return exitErr.Code
}
