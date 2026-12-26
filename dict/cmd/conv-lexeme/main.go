package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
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

	scanner := bufio.NewScanner(in)

	if !scanner.Scan() {
		return fmt.Errorf("no headings")
	}
	_ = scanner.Text()

	var list []string

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= 7 {
			continue
		}
		reading := cols[1]
		cand := cols[2]
		category := cols[4]
		kind := cols[6]
		//stem := cols[7]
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
		if cand == kana.HiraToKata(reading) {
			continue
		}

		switch category {
		case "名詞", "固有名詞":
			list = tool.AppendEntry(list, reading, cand)
		default:
			stem, okuri := tool.SplitOkuri(cand)
			if okuri == "" {
				list = tool.AppendEntry(list, reading, cand)
			} else {
				r, _ := utf8.DecodeRuneInString(okuri)
				consonant := tool.Consonant(r)
				stemLen := len(reading) - len(okuri)
				if stemLen >= 0 {
					fixedReading := reading[:stemLen]
					switch category {
					case "代名詞", "数詞", "前置詞", "接頭辞", "接尾辞", "接続詞", "連体詞", "名詞句", "成句", "慣用句", "ことわざ", "感動詞", "句", "名詞的慣用句":
						list = tool.AppendEntry(list, reading, cand)
						list = tool.AppendEntry(
							list, fixedReading+string(consonant), stem,
						)
					case "形容詞", "形容動詞", "副詞", "連語":
						list = tool.AppendEntry(
							list, fixedReading+string(consonant), stem,
						)
						if consonant == 'i' {
							list = tool.AppendEntry(
								list, fixedReading+"k", stem,
							)
						}
					case "動詞":
						if kind != "サ行変格活用" && kind != "サ行変格活用 (古典文法)" {
							list = tool.AppendEntry(
								list, fixedReading+string(consonant), stem,
							)
						}
						if strings.HasSuffix(kind, "行上一段活用") {
							break
						}
						if strings.HasSuffix(kind, "行下一段活用") {
							break
						}
						if strings.HasSuffix(kind, "行上二段活用") {
							break
						}
						if strings.HasSuffix(kind, "行下二段活用") {
							break
						}
						if strings.HasSuffix(kind, "カ行四段活用") {
							break
						}
						if strings.HasSuffix(kind, "ラ行変格活用") {
							break
						}
						switch kind {
						case "サ行変格活用", "サ行変格活用 (古典文法)":
							list = tool.AppendEntry(list, fixedReading, stem)
						case "カ行五段活用", "ガ行五段活用":
							if stem == "行" {
								list = tool.AppendEntry(
									list, fixedReading+"t", stem,
								)
							} else {
								if consonant == 'k' || consonant == 'g' {
									list = tool.AppendEntry(
										list, fixedReading+"i", stem,
									)
								}
							}
						case "サ行五段活用":
							// none
						case "タ行五段活用":
							//list = tool.AppendEntry(
							//	list, fixedReading+"t", stem,
							//)
						case "ナ行五段活用":
							//list = tool.AppendEntry(
							//	list, fixedReading+"n", stem,
							//)
						case "バ行五段活用":
							if consonant == 'b' {
								list = tool.AppendEntry(
									list, fixedReading+"n", stem,
								)
							}
						case "マ行五段活用":
							if consonant == 'm' {
								list = tool.AppendEntry(
									list, fixedReading+"n", stem,
								)
							}
						case "ラ行五段活用":
							if consonant == 'r' {
								list = tool.AppendEntry(
									list, fixedReading+"t", stem,
								)
							}
						case "ワ行五段活用":
							if consonant == 'w' {
								list = tool.AppendEntry(
									list, fixedReading+"t", stem,
								)
							}
						default:
							list = tool.AppendCommentEntry(
								list, reading, cand, category+" "+kind, "onbin",
							)
						}
					default:
						list = tool.AppendCommentEntry(
							list, reading, cand, category+" "+kind, "testing",
						)
					}
				} else {
					list = tool.AppendCommentEntry(
						list, reading, cand, category+" "+kind, "invalid stem",
					)
				}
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
