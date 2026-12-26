package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"tea.kareha.org/cup/kakiko/dict/internal/tool"
	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func main() {
	in, err := os.Open(os.Args[1])
	if err != nil {
		fatal(err)
	}

	scanner := bufio.NewScanner(in)

	if !scanner.Scan() {
		fatal(fmt.Errorf("no headings"))
	}
	_ = scanner.Text()

	var list []string

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= 2 {
			continue
		}
		reading := cols[2]
		cand := cols[1]
		if reading == "" || cand == "" {
			continue
		}

		reading = kana.KataToHira(reading)

		if !dict.IsValidReading(reading) {
			continue
		}

		if cand == reading {
			continue
		}

		list = tool.AppendEntry(list, reading, cand)
	}

	if err = scanner.Err(); err != nil {
		fatal(err)
	}

	if err = tool.Write(os.Stdout, list); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
