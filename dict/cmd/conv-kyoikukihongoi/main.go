package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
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

	readingIdx, err := strconv.ParseUint(os.Args[2], 10, 32)
	if err != nil {
		fatal(err)
	}
	candIdx, err := strconv.ParseUint(os.Args[3], 10, 32)
	if err != nil {
		fatal(err)
	}
	kindIdx, err := strconv.ParseUint(os.Args[4], 10, 32)
	if err != nil {
		fatal(err)
	}

	scanner := bufio.NewScanner(in)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	if !scanner.Scan() {
		fatal(fmt.Errorf("no headings"))
	}
	_ = scanner.Text()

	lang, err := regexp.Compile("〔.+〕")
	if err != nil {
		fatal(err)
	}
	remove, err := regexp.Compile("[×△〈〉《》←]")
	if err != nil {
		fatal(err)
	}
	remove2, err := regexp.Compile("（.*?）")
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
		if len(cols) <= int(kindIdx) {
			continue
		}
		reading := cols[readingIdx]
		cands := cols[candIdx]
		kinds := cols[kindIdx]
		if reading == "" || cands == "" || kinds == "" {
			continue
		}

		cands = string(lang.ReplaceAll([]byte(cands), []byte{}))
		cands = string(remove.ReplaceAll([]byte(cands), []byte{}))
		cands = string(remove2.ReplaceAll([]byte(cands), []byte{}))
		cands = alnum.Normalize(cands)
		if alpha.Match([]byte(cands)) {
			reading, cands = cands, reading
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

		candList := strings.Split(cands, "・")
		kindList := strings.Split(kinds, "・")
		for _, cand := range candList {
			if cand == reading {
				continue
			}

			var results []string

			for _, kind := range kindList {
				switch kind {
				case "名", "代", "ス自", "ス自他", "ス他", "接", "感", "接頭",
					"接尾", "造":
					results = append(
						results, fmt.Sprintf("%s /%s/ ;%s", reading, cand, kind),
					)
				case "五自", "五自他", "五他", "四自", "四自他", "四他", "カ変自",
					"カ変自他", "カ変他", "サ変自", "サ変自他", "サ変他", "上一自",
					"上一自他", "上一他", "下一自", "下一自他", "下一他", "上二自",
					"上二自他", "上二他", "下二自", "下二自他", "下二他", "形",
					"形ク", "形動", "副", "連体", "格助", "間助", "係助", "終助",
					"副助", "接助", "助動", "連語":
					stem, okuri := kana.SplitOkuri(cand)
					if okuri == "" {
						results = append(
							results, fmt.Sprintf("%s /%s/ ;%s", reading, cand, kind),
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
									"%s /%s/ ;%s",
									fixedReading+string(consonant),
									stem,
									kind,
								),
							)
							switch consonant {
							case 'i':
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s",
										fixedReading+"k",
										stem,
										kind,
									),
								)
							case 'k':
								if stem == "行" {
									results = append(
										results,
										fmt.Sprintf(
											"%s /%s/ ;%s",
											fixedReading+"t",
											stem,
											kind,
										),
									)
								} else {
									results = append(
										results,
										fmt.Sprintf(
											"%s /%s/ ;%s",
											fixedReading+"i",
											stem,
											kind,
										),
									)
								}
							case 'g':
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"i", stem, kind,
									),
								)
							case 'b':
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"n", stem, kind,
									),
								)
							case 'm':
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"n", stem, kind,
									),
								)
							case 'r':
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"t", stem, kind,
									),
								)
							case 'w':
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"t", stem, kind,
									),
								)
							case 'u':
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"w", stem, kind,
									),
								)
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"i", stem, kind,
									),
								)
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"e", stem, kind,
									),
								)
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"o", stem, kind,
									),
								)
								results = append(
									results,
									fmt.Sprintf(
										"%s /%s/ ;%s", fixedReading+"t", stem, kind,
									),
								)
							case 'z':
								if r == 'じ' {
									results = append(
										results,
										fmt.Sprintf(
											"%s /%s/ ;%s",
											fixedReading+"j",
											stem,
											kind,
										),
									)
								}
							}
						} else {
							results = append(
								results,
								fmt.Sprintf(
									"%s /%s/ ;%s (invalid stem)",
									reading,
									cand,
									kind,
								),
							)
						}
					}
				case "トス自", "トタル":
					results = append(
						results, fmt.Sprintf("%s /%s/ ;%s", reading, cand, kind),
					)
					results = append(
						results, fmt.Sprintf("%st /%s/ ;%s", reading, cand, kind),
					)
				default:
					results = append(
						results,
						fmt.Sprintf(
							";%s /%s/ ;%s (unknown kind)", reading, cand, kind,
						),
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
	}

	if err = scanner.Err(); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
