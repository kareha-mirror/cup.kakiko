package main

import (
	"fmt"
	"os"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func main() {
	d := dict.NewMemDict(os.Args[1])

	m := map[string]string{}

	r, err := os.Open(os.Args[2])
	if err != nil {
		fatal(err)
	}
	defer r.Close()

	err = dict.Load(r, m)
	if err != nil {
		fatal(err)
	}

	for reading, cands := range m {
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
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
