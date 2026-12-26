package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"tea.kareha.org/cup/kakiko/dict/internal/tool"
	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

func realMain() (totalErr error) {
	in, err := os.Open(os.Args[1])
	if err != nil {
		return err
	}
	defer func() {
		if err := in.Close(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()

	scanner := bufio.NewScanner(in)

	if !scanner.Scan() {
		return fmt.Errorf("no headings")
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
		return err
	}

	if err = tool.Write(os.Stdout, list); err != nil {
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
