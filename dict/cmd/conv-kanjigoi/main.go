package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func main() {
	in, err := os.Open(os.Args[1])
	if err != nil {
		fatal(err)
	}
	defer in.Close()

	readingIdx := 2
	candIdx := 3

	scanner := bufio.NewScanner(in)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	head, err := regexp.Compile("^(　|～)")
	if err != nil {
		fatal(err)
	}
	reject, err := regexp.Compile("Ｓ")
	if err != nil {
		fatal(err)
	}
	remove, err := regexp.Compile("（.*）")
	if err != nil {
		fatal(err)
	}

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

		var results []string

		stem, okuri := kana.SplitOkuri(cand)
		if okuri == "" {
			results = append(results, fmt.Sprintf("%s /%s/", reading, cand))
		} else {
			r, _ := utf8.DecodeRuneInString(okuri)
			consonant := kana.Consonant(r)
			stemLen := len(reading) - len(okuri)
			if stemLen >= 0 {
				fixedReading := reading[:stemLen]
				results = append(
					results,
					fmt.Sprintf("%s /%s/", fixedReading+string(consonant), stem),
				)
				switch consonant {
				case 'i':
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"k", stem),
					)
				case 'k':
					if stem == "行" {
						results = append(
							results,
							fmt.Sprintf("%s /%s/", fixedReading+"t", stem),
						)
					} else {
						results = append(
							results,
							fmt.Sprintf("%s /%s/", fixedReading+"i", stem),
						)
					}
				case 'g':
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"i", stem),
					)
				case 'b':
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"n", stem),
					)
				case 'm':
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"n", stem),
					)
				case 'r':
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"t", stem),
					)
				case 'w':
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"t", stem),
					)
				case 'u':
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"w", stem),
					)
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"i", stem),
					)
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"e", stem),
					)
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"o", stem),
					)
					results = append(
						results,
						fmt.Sprintf("%s /%s/", fixedReading+"t", stem),
					)
				case 'z':
					if r == 'じ' {
						results = append(
							results,
							fmt.Sprintf("%s /%s/", fixedReading+"j", stem),
						)
					}
				}
			} else {
				results = append(
					results,
					fmt.Sprintf("%s /%s/ ;(invalid stem)", reading, cand),
				)
			}
		}

		for _, result := range results {
			_, err := writer.WriteString(result + "\n")
			if err != nil {
				fatal(err)
			}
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
