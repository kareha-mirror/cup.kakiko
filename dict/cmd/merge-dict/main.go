package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"tea.kareha.org/cup/kakiko/dict/internal/tool"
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
		if err := tool.Sort(table); err != nil {
			return err
		}
		if err := dict.Save(os.Stdout, table); err != nil {
			return err
		}
	} else {
		if err := tool.Uniq(table); err != nil {
			return err
		}
		if err := dict.Save(os.Stdout, table); err != nil {
			return err
		}
	}

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
