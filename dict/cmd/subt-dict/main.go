package main

import (
	"errors"
	"fmt"
	"os"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

func realMain() (totalErr error) {
	d := dict.NewMemDict(os.Args[1])
	if err := d.Sort(); err != nil { // also ensure loaded
		return err
	}

	table := map[string]string{}

	in, err := os.Open(os.Args[2])
	if err != nil {
		return err
	}
	defer func() {
		if err := in.Close(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()

	if err = dict.Load(in, table); err != nil {
		return err
	}

	for reading, cands := range table {
		candList, err := dict.ParseSeq(cands)
		if err != nil {
			fmt.Fprintf(
				os.Stderr, "[warn]%v: reading=%s, cands=%s\n",
				err, reading, cands,
			)
		}

		for _, cand := range candList {
			d.Remove(reading, cand)
		}
	}

	if err := d.SaveSorted(os.Stdout); err != nil {
		return err
	}

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
