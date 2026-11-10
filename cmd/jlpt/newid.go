package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/djlauk/jlpt-prep/internal/content"
)

const maxNewIDs = 1000

// runNewID prints random IDs for questions and groups, one per line.
func runNewID(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("newid", flag.ContinueOnError)
	fs.SetOutput(stderr)
	n := fs.Int("n", 1, fmt.Sprintf("number of IDs (1 to %d)", maxNewIDs))
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: jlpt newid [-n count]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 || *n < 1 || *n > maxNewIDs {
		fs.Usage()
		return 2
	}
	for range *n {
		id, err := content.NewID()
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, id)
	}
	return 0
}
