// Command disiscanner is the DisiScanner CLI.
//
// Exit codes: 0 success, 1 CI gate failed, 2 error.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"disiscanner/cli"

	// Register every built-in collector's checks into the default registry.
	_ "disiscanner/collectors/all"
)

func main() {
	err := cli.NewRootCmd().ExecuteContext(context.Background())
	if err != nil {
		var gate *cli.GateError
		if !errors.As(err, &gate) { // the gate already printed its verdict
			fmt.Fprintln(os.Stderr, "disiscanner:", err)
		}
	}
	os.Exit(cli.ExitCode(err))
}
