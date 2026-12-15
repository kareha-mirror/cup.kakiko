package main

import (
	"fmt"
	"os"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func main() {
	m := map[string]string{}

	r, err := os.Open(os.Args[1])
	if err != nil {
		fatal(err)
	}
	defer r.Close()

	err = dict.Load(r, m)
	if err != nil {
		fatal(err)
	}

	sum := 0
	for _, cands := range m {
		candList := strings.Split(cands[1:len(cands)-1], "/")
		sum += len(candList)
	}

	fmt.Printf("%d readings\n", len(m));
	fmt.Printf("%d cands\n", sum);
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
