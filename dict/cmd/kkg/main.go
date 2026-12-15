package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"tea.kareha.org/cup/kakiko/internal/kana"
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
	remove, err := regexp.Compile("[×△〈〉]")
	if err != nil {
		fatal(err)
	}
	alpha, err := regexp.Compile("[a-zA-Z]+")
	if err != nil {
		fatal(err)
	}

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) < 5 {
			continue
		}
		reading := cols[readingIdx]
		cands := cols[candIdx]
		kind := cols[kindIdx]
		if reading == "" || cands == "" || kind == "" {
			continue
		}

		cands = string(lang.ReplaceAll([]byte(cands), []byte{}))
		cands = string(remove.ReplaceAll([]byte(cands), []byte{}))
		candList := strings.Split(cands, "・")
		for _, cand := range candList {
			if alpha.Match([]byte(cand)) {
				reading, cand = cand, reading
			}

			var result string
			switch kind {
			case "名", "名・接頭", "名・接尾", "名・副", "名・形動", "名・副・形動", "名・感", "接尾", "副", "形動", "副・形動", "代", "接・副", "造", "連語", "感":
				result = fmt.Sprintf("%s /%s/", reading, cand)
			case "形動・副":
				result = fmt.Sprintf("%s /%s/", reading, cand)
				if !alpha.Match([]byte(reading)) {
					result += fmt.Sprintf("\n%sn /%s/", reading, cand)
				}
			case "名・ス自", "名・ス他", "名・ス自他":
				result = fmt.Sprintf("%s /%s/", reading, cand)
				if !alpha.Match([]byte(reading)) {
					result += fmt.Sprintf("\n%ss /%s/", reading, cand)
				}
			case "形", "サ変自", "サ変他", "五自", "五他", "五自他", "上一自", "上一他", "下一自", "下一他", "下一自他", "連体":
				stem, okuri := kana.SplitOkuri(cand)
				fixedReading := reading
				if okuri != "" {
					r, _ := utf8.DecodeRuneInString(okuri)
					consonant := kana.Consonant(r)
					stemLen := len(fixedReading) - len(okuri)
					if stemLen < 0 {
						continue
					}
					fixedReading = reading[:stemLen] + string(consonant)
				}
				result = fmt.Sprintf("%s /%s/", fixedReading, stem)
			case "トス自", "トタル":
				result = fmt.Sprintf("%st /%s/", reading, cand)
			default:
				result = fmt.Sprintf(";%s /%s/ ;%s", reading, cand, kind)
			}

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
