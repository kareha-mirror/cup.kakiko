package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"tea.kareha.org/cup/kakiko/dict/internal/tool"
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

	var list []string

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
			if cand == "" {
				continue
			}
			if cand == reading {
				continue
			}

			for _, kind := range kindList {
				switch kind {
				case "名", "代", "ス自", "ス自他", "ス他", "接", "感", "接頭",
					"接尾", "造":
					list = dict.AppendFatEntry(list, reading, cand, kind)
				case "五自", "五自他", "五他", "四自", "四自他", "四他", "カ変自",
					"カ変自他", "カ変他", "サ変自", "サ変自他", "サ変他", "上一自",
					"上一自他", "上一他", "下一自", "下一自他", "下一他", "上二自",
					"上二自他", "上二他", "下二自", "下二自他", "下二他", "形",
					"形ク", "形動", "副", "連体", "格助", "間助", "係助", "終助",
					"副助", "接助", "助動", "連語":
					stem, okuri := kana.SplitOkuri(cand)
					if okuri == "" {
						list = dict.AppendFatEntry(list, reading, cand, kind)
					} else {
						r, _ := utf8.DecodeRuneInString(okuri)
						consonant := kana.Consonant(r)
						stemLen := len(reading) - len(okuri)
						if stemLen >= 0 {
							fixedReading := reading[:stemLen]
							list = dict.AppendFatEntry(
								list, fixedReading+string(consonant), stem, kind,
							)
							switch consonant {
							case 'i':
								list = dict.AppendFatEntry(
									list, fixedReading+"k", stem, kind,
								)
							case 'k':
								if stem == "行" {
									list = dict.AppendFatEntry(
										list, fixedReading+"t", stem, kind,
									)
								} else {
									list = dict.AppendFatEntry(
										list, fixedReading+"i", stem, kind,
									)
								}
							case 'g':
								list = dict.AppendFatEntry(
									list, fixedReading+"i", stem, kind,
								)
							case 'b':
								list = dict.AppendFatEntry(
									list, fixedReading+"n", stem, kind,
								)
							case 'm':
								list = dict.AppendFatEntry(
									list, fixedReading+"n", stem, kind,
								)
							case 'r':
								list = dict.AppendFatEntry(
									list, fixedReading+"t", stem, kind,
								)
							case 'w':
								list = dict.AppendFatEntry(
									list, fixedReading+"t", stem, kind,
								)
							case 'u':
								list = dict.AppendFatEntry(
									list, fixedReading+"w", stem, kind,
								)
								list = dict.AppendFatEntry(
									list, fixedReading+"i", stem, kind,
								)
								list = dict.AppendFatEntry(
									list, fixedReading+"e", stem, kind,
								)
								list = dict.AppendFatEntry(
									list, fixedReading+"o", stem, kind,
								)
								list = dict.AppendFatEntry(
									list, fixedReading+"t", stem, kind,
								)
							case 'z':
								if r == 'じ' {
									list = dict.AppendFatEntry(
										list, fixedReading+"j", stem, kind,
									)
								}
							}
						} else {
							list = dict.AppendFatEntry(
								list, reading, cand, kind+" (invalid stem)",
							)
						}
					}
				case "トス自", "トタル":
					list = dict.AppendFatEntry(list, reading, cand, kind)
					list = dict.AppendFatEntry(list, reading+"t", cand, kind)
				default:
					list = dict.AppendFatEntry(
						list, reading, cand, kind+" (unknown kind)",
					)
				}
			}
		}
	}

	if err = scanner.Err(); err != nil {
		fatal(err)
	}

	if err = tool.SortAndWrite(os.Stdout, list); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
