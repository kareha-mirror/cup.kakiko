package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

func realMain() (totalErr error) {
	var sorting bool

	flag.BoolVar(&sorting, "sort", false, "sort candidates in string order")
	flag.Parse()

	table := map[string]string{}

	for _, path := range flag.Args() {
		var in *os.File
		var err error
		if path == "-" {
			in = os.Stdin
		} else {
			in, err = os.Open(path)
			if err != nil {
				return err
			}
			defer func() {
				if err := in.Close(); err != nil {
					totalErr = errors.Join(totalErr, err)
				}
			}()
		}

		err = dict.Load(in, table)
		if err != nil {
			return err
		}
	}

	if sorting {
		dict.SaveSorted(os.Stdout, table)
	} else {
		dict.Save(os.Stdout, table)
	}

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
