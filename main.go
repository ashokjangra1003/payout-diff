package main

import (
	"fmt"
	"io"
	"os"
)

func run(args []string, w io.Writer) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: payout-diff orders.csv settled.csv")
	}
	a, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer a.Close()
	b, err := os.Open(args[1])
	if err != nil {
		return err
	}
	defer b.Close()
	return compare(a, b, w)
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
