package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/kana"
)

func main() {
	in, err := os.Open(os.Args[1])
	if err != nil {
		fatal(err)
	}
	defer in.Close()

	scanner := bufio.NewScanner(in)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, " ")
		if len(cols) > 0 {
			cols[0] = kana.KataToHira(cols[0])
		}

		_, err := writer.WriteString(strings.Join(cols, " ") + "\n")
		if err != nil {
			fatal(err)
		}
	}
	if err = scanner.Err(); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
