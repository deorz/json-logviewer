package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"x5d-logviewer/internal/logcli"
)

func main() {
	opts, err := logcli.ParseOptions(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stdout, logcli.UsageText())
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if err := logcli.Run(os.Stdin, os.Stdout, opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
