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
	list := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= 6 {
			continue
		}
		reading := cols[3]
		reading = strings.ReplaceAll(reading, "\"", "")
		reading = kana.KataToHira(reading)
		cand := cols[6]
		cand = strings.ReplaceAll(cand, "\"", "")

		if !dict.IsValidReading(reading) {
			continue
		}

		list = dict.AppendEntry(list, reading, cand)

		if strings.HasSuffix(cand, "都") {
			list = dict.AppendEntry(list,
				reading[:len(reading)-len("と")],
				cand[:len(cand)-len("都")],
			)
			//} else if strings.HasSuffix(cand, "道") {
			//	list = dict.AppendEntry(list,
			//		reading[:len(reading)-len("どう")],
			//		cand[:len(cand)-len("道")],
			//	)
		} else if strings.HasSuffix(cand, "府") {
			list = dict.AppendEntry(list,
				reading[:len(reading)-len("ふ")],
				cand[:len(cand)-len("府")],
			)
		} else if strings.HasSuffix(cand, "県") {
			list = dict.AppendEntry(list,
				reading[:len(reading)-len("けん")],
				cand[:len(cand)-len("県")],
			)
		}
	}
	if err = scanner.Err(); err != nil {
		return err
	}

	if err = tool.SortAndWrite(os.Stdout, list); err != nil {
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
