package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/kana"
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
	writer := bufio.NewWriter(os.Stdout)
	defer func() {
		if err := writer.Flush(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, " ")
		if len(cols) > 0 {
			cols[0] = kana.KataToHira(cols[0])
		}

		_, err := writer.WriteString(strings.Join(cols, " ") + "\n")
		if err != nil {
			return err
		}
	}
	if err = scanner.Err(); err != nil {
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
