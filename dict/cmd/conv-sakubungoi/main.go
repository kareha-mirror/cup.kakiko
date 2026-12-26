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

	readingIdx := 0
	candIdx := 1
	kindIdx := 2

	scanner := bufio.NewScanner(in)

	exclude, err := regexp.Compile("（.*名）")
	if err != nil {
		return err
	}
	remove, err := regexp.Compile("[（）]")
	if err != nil {
		return err
	}
	comma, err := regexp.Compile("，")
	if err != nil {
		return err
	}
	alpha, err := regexp.Compile("^[-a-zA-Z ()]+$")
	if err != nil {
		return err
	}

	var list []string

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= kindIdx {
			continue
		}
		reading := cols[readingIdx]
		cands := cols[candIdx]
		kind := cols[kindIdx]
		if reading == "" || cands == "" {
			continue
		}

		if exclude.Match([]byte(cands)) {
			continue
		}

		cands = remove.ReplaceAllString(cands, "")
		cands = comma.ReplaceAllString(cands, "、")

		cands = tool.NormalizeAlnum(cands)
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
		if len(candList) > 1 {
			_, body := tool.SplitHead(candList[len(candList)-1])
			for i := 0; i < len(candList)-1; i++ {
				candList[i] = candList[i] + body
			}
		}

		for _, cand := range candList {
			if cand == reading {
				continue
			}

			// sakubun: ダ 副 動 形 感 接 連
			switch kind {
			case "", "ダ", "感", "接":
				list = tool.AppendFatEntry(list, reading, cand, kind)
			case "副", "形", "動", "連":
				stem, okuri := tool.SplitOkuri(cand)
				if okuri == "" {
					list = tool.AppendFatEntry(list, reading, cand, kind)
				} else {
					r, _ := utf8.DecodeRuneInString(okuri)
					consonant := tool.Consonant(r)
					stemLen := len(reading) - len(okuri)
					if stemLen >= 0 {
						fixedReading := reading[:stemLen]
						list = tool.AppendFatEntry(
							list, fixedReading+string(consonant), stem, kind,
						)
						switch consonant {
						case 'i':
							list = tool.AppendFatEntry(
								list, fixedReading+"k", stem, kind,
							)
						case 'k':
							if stem == "行" {
								list = tool.AppendFatEntry(
									list, fixedReading+"t", stem, kind,
								)
							} else {
								list = tool.AppendFatEntry(
									list, fixedReading+"i", stem, kind,
								)
							}
						case 'g':
							list = tool.AppendFatEntry(
								list, fixedReading+"i", stem, kind,
							)
						case 'b':
							list = tool.AppendFatEntry(
								list, fixedReading+"n", stem, kind,
							)
						case 'm':
							list = tool.AppendFatEntry(
								list, fixedReading+"n", stem, kind,
							)
						case 'r':
							list = tool.AppendFatEntry(
								list, fixedReading+"t", stem, kind,
							)
						case 'w':
							list = tool.AppendFatEntry(
								list, fixedReading+"t", stem, kind,
							)
						case 'u':
							list = tool.AppendFatEntry(
								list, fixedReading+"w", stem, kind,
							)
							list = tool.AppendFatEntry(
								list, fixedReading+"i", stem, kind,
							)
							list = tool.AppendFatEntry(
								list, fixedReading+"e", stem, kind,
							)
							list = tool.AppendFatEntry(
								list, fixedReading+"o", stem, kind,
							)
							list = tool.AppendFatEntry(
								list, fixedReading+"t", stem, kind,
							)
						case 'z':
							if r == 'じ' {
								list = tool.AppendFatEntry(
									list, fixedReading+"j", stem, kind,
								)
							}
						}
					} else {
						list = tool.AppendCommentEntry(
							list, reading, cand, kind, "invalid stem",
						)
					}
				}
			default:
				list = tool.AppendCommentEntry(
					list, reading, cand, kind, "unknown kind",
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
