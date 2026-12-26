package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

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

	readingIdx := 2
	candIdx := 3

	scanner := bufio.NewScanner(in)

	head, err := regexp.Compile("^(　|～)")
	if err != nil {
		return err
	}
	reject, err := regexp.Compile("Ｓ")
	if err != nil {
		return err
	}
	remove, err := regexp.Compile("（.*）")
	if err != nil {
		return err
	}

	var list []string

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= candIdx {
			continue
		}
		reading := kana.KataToHira(cols[readingIdx])
		reading = head.ReplaceAllString(reading, "")
		if reject.Match([]byte(reading)) {
			continue
		}
		reading = remove.ReplaceAllString(reading, "")
		cand := cols[candIdx]
		if reject.MatchString(cand) {
			continue
		}
		cand = remove.ReplaceAllString(cand, "")
		if reading == "" || cand == "" {
			continue
		}
		reading = kana.KataToHira(reading)
		if cand == reading {
			continue
		}

		if !dict.IsValidReading(reading) {
			continue
		}

		stem, okuri := tool.SplitOkuri(cand)
		if okuri == "" {
			list = tool.AppendEntry(list, reading, cand)
		} else {
			r, _ := utf8.DecodeRuneInString(okuri)
			consonant := tool.Consonant(r)
			stemLen := len(reading) - len(okuri)
			if stemLen >= 0 {
				fixedReading := reading[:stemLen]
				list = tool.AppendEntry(list, fixedReading+string(consonant), stem)
				switch consonant {
				case 'i':
					list = tool.AppendEntry(list, fixedReading+"k", stem)
				case 'k':
					if stem == "行" {
						list = tool.AppendEntry(list, fixedReading+"t", stem)
					} else {
						list = tool.AppendEntry(list, fixedReading+"i", stem)
					}
				case 'g':
					list = tool.AppendEntry(list, fixedReading+"i", stem)
				case 'b':
					list = tool.AppendEntry(list, fixedReading+"n", stem)
				case 'm':
					list = tool.AppendEntry(list, fixedReading+"n", stem)
				case 'r':
					list = tool.AppendEntry(list, fixedReading+"t", stem)
				case 'w':
					list = tool.AppendEntry(list, fixedReading+"t", stem)
				case 'u':
					list = tool.AppendEntry(list, fixedReading+"w", stem)
					list = tool.AppendEntry(list, fixedReading+"i", stem)
					list = tool.AppendEntry(list, fixedReading+"e", stem)
					list = tool.AppendEntry(list, fixedReading+"o", stem)
					list = tool.AppendEntry(list, fixedReading+"t", stem)
				case 'z':
					if r == 'じ' {
						list = tool.AppendEntry(list, fixedReading+"j", stem)
					}
				}
			} else {
				list = tool.AppendCommentEntry(
					list, reading, cand, "", "invalid stem",
				)
			}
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
