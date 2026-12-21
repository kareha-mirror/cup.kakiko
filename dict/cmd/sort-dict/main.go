package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func fatal(a ...any) {
	fmt.Fprintln(os.Stderr, a...)
	os.Exit(1)
}

var rm map[rune]uint64

func main() {
	rm = map[rune]uint64{}

	in, err := os.Open(os.Args[1])
	if err != nil {
		fatal(err)
	}
	defer in.Close()

	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "\t")
		runes := []rune(parts[0])
		count, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			fatal(err)
		}
		rm[runes[0]] = count
	}
	if err = scanner.Err(); err != nil {
		fatal(err)
	}

	m := map[string]string{}

	if err = dict.LoadAllowKata(os.Stdin, m); err != nil {
		fatal(err)
	}

	for reading, seq := range m {
		m[reading], err = sortSeq(seq)
		if err != nil {
			fatal(err)
		}
	}

	dict.Save(os.Stdout, m)
}

type Cands []string

func (c Cands) Len() int      { return len(c) }
func (c Cands) Swap(i, j int) { c[i], c[j] = c[j], c[i] }
func (c Cands) Less(i, j int) bool {
	iRunes := []rune{}
	for _, r := range c[i] {
		if !kana.IsKana(r) {
			iRunes = append(iRunes, r)
		}
	}

	jRunes := []rune{}
	for _, r := range c[j] {
		if !kana.IsKana(r) {
			jRunes = append(jRunes, r)
		}
	}

	var iCount uint64
	if len(iRunes) > 0 {
		for _, r := range iRunes {
			iCount += rm[r]
		}
		iCount /= uint64(len(iRunes))
	}

	var jCount uint64
	if len(jRunes) > 0 {
		for _, r := range jRunes {
			jCount += rm[r]
		}
		jCount /= uint64(len(jRunes))
	}

	if iCount == jCount {
		return c[i] < c[j]
	}
	return iCount > jCount
}

func sortSeq(seq string) (string, error) {
	cands, err := dict.ParseSeq(seq)
	if err != nil {
		return "", err
	}
	m := map[string]bool{}
	for _, cand := range cands {
		m[cand] = true
	}
	list := Cands{}
	for c := range m {
		list = append(list, c)
	}
	sort.Sort(list)

	buf := strings.Builder{}
	if len(list) > 0 {
		for _, word := range list {
			buf.WriteRune('/')
			buf.WriteString(dict.Escape(word))
		}
		buf.WriteRune('/')
	}
	return buf.String(), nil
}
