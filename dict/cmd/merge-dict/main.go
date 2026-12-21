package main

import (
	"errors"
	"fmt"
	"os"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

func realMain() (totalErr error) {
	table := map[string]string{}

	for _, path := range os.Args[1:] {
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() {
			if err := in.Close(); err != nil {
				totalErr = errors.Join(totalErr, err)
			}
		}()

		err = dict.LoadAllowKata(in, table)
		if err != nil {
			return err
		}
	}

	dict.SaveSorted(os.Stdout, table)

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
