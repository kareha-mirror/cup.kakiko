package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"tea.kareha.org/cup/kakiko/internal/alnum"
	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func main() {
	in, err := os.Open(os.Args[1])
	if err != nil {
		fatal(err)
	}
	defer in.Close()

	bodyIdx := 0
	kindIdx := 1

	scanner := bufio.NewScanner(in)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	paired, err := regexp.Compile("（.+）")
	if err != nil {
		fatal(err)
	}
	exclude, err := regexp.Compile("（.*名）|，")
	if err != nil {
		fatal(err)
	}
	alpha, err := regexp.Compile("^[-a-zA-Z ()]+$")
	if err != nil {
		fatal(err)
	}

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= kindIdx {
			continue
		}
		body := cols[bodyIdx]
		kind := cols[kindIdx]
		if body == "" || kind == "" {
			continue
		}

		if !paired.Match([]byte(body)) {
			continue
		}
		if exclude.Match([]byte(body)) {
			continue
		}

		pair := strings.Split(body, "（")
		if len(pair) < 2 {
			continue
		}
		reading := pair[0]
		cand := strings.Replace(pair[1], "）", "", 1)

		cand = alnum.Normalize(cand)
		if alpha.Match([]byte(cand)) {
			reading, cand = cand, reading
		}
		if alpha.Match([]byte(reading)) {
			reading = strings.ReplaceAll(reading, " ", "")
			reading = strings.ReplaceAll(reading, "-", "")
			reading = strings.ReplaceAll(reading, "(", "")
			reading = strings.ReplaceAll(reading, ")", "")
		}

		reading = kana.KataToHira(reading)

		if !dict.IsValidReading(reading) {
			continue
		}

		if cand == reading {
			continue
		}
		if strings.HasSuffix(cand, "のこと") {
			continue
		}
		if strings.HasSuffix(cand, "の意") {
			continue
		}
		if strings.HasSuffix(cand, "た意") {
			continue
		}
		if strings.HasSuffix(cand, "る意") {
			continue
		}

		var results []string

		// yogi: 代 副 動 名 形 形動 感 接 数 連体
		// ehon: 代 副 動 名 形 感 接 連
		switch kind {
		case "代", "名", "感", "接", "数":
			results = append(
				results,
				fmt.Sprintf("%s /%s/ ;%s", reading, cand, kind),
			)
		case "副", "動", "形", "形動", "連体", "連":
			stem, okuri := kana.SplitOkuri(cand)
			if okuri == "" {
				results = append(
					results,
					fmt.Sprintf("%s /%s/ ;%s", reading, cand, kind),
				)
			} else {
				r, _ := utf8.DecodeRuneInString(okuri)
				consonant := kana.Consonant(r)
				stemLen := len(reading) - len(okuri)
				if stemLen >= 0 {
					fixedReading := reading[:stemLen]
					results = append(
						results,
						fmt.Sprintf(
							"%s /%s/ ;%s", fixedReading+string(consonant), stem, kind,
						),
					)
					switch consonant {
					case 'i':
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"k", stem, kind),
						)
					case 'k':
						if stem == "行" {
							results = append(
								results,
								fmt.Sprintf(
									"%s /%s/ ;%s", fixedReading+"t", stem, kind,
								),
							)
						} else {
							results = append(
								results,
								fmt.Sprintf(
									"%s /%s/ ;%s", fixedReading+"i", stem, kind,
								),
							)
						}
					case 'g':
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"i", stem, kind),
						)
					case 'b':
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"n", stem, kind),
						)
					case 'm':
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"n", stem, kind),
						)
					case 'r':
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"t", stem, kind),
						)
					case 'w':
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"t", stem, kind),
						)
					case 'u':
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"w", stem, kind),
						)
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"i", stem, kind),
						)
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"e", stem, kind),
						)
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"o", stem, kind),
						)
						results = append(
							results,
							fmt.Sprintf("%s /%s/ ;%s", fixedReading+"t", stem, kind),
						)
					case 'z':
						if r == 'じ' {
							results = append(
								results,
								fmt.Sprintf(
									"%s /%s/ ;%s", fixedReading+"j", stem, kind,
								),
							)
						}
					}
				} else {
					results = append(
						results,
						fmt.Sprintf(
							"%s /%s/ ;%s (invalid stem)", reading, cand, kind,
						),
					)
				}
			}
		default:
			results = append(
				results,
				fmt.Sprintf(";%s /%s/ ;%s (unknown kind)", reading, cand, kind),
			)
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
