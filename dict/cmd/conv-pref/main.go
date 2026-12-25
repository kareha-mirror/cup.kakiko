package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

func appendEntry(list []string, reading, cand string) []string {
	if cand == reading {
		return list
	}
	return append(list, fmt.Sprintf("%s /%s/", reading, cand))
}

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

		list = appendEntry(list, reading, cand)

		if strings.HasSuffix(cand, "都") {
			list = appendEntry(list,
				reading[:len(reading)-len("と")],
				cand[:len(cand)-len("都")],
			)
			//} else if strings.HasSuffix(cand, "道") {
			//	list = appendEntry(list,
			//		reading[:len(reading)-len("どう")],
			//		cand[:len(cand)-len("道")],
			//	)
		} else if strings.HasSuffix(cand, "府") {
			list = appendEntry(list,
				reading[:len(reading)-len("ふ")],
				cand[:len(cand)-len("府")],
			)
		} else if strings.HasSuffix(cand, "県") {
			list = appendEntry(list,
				reading[:len(reading)-len("けん")],
				cand[:len(cand)-len("県")],
			)
		}
	}
	if err = scanner.Err(); err != nil {
		return err
	}

	uniq := map[string]struct{}{}
	for _, item := range list {
		uniq[item] = struct{}{}
	}
	results := []string{}
	for item := range uniq {
		results = append(results, item)
	}
	sort.Strings(results)

	writer := bufio.NewWriter(os.Stdout)
	defer func() {
		if err := writer.Flush(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()
	for _, result := range results {
		_, err := writer.WriteString(result + "\n")
		if err != nil {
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
