package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"tea.kareha.org/cup/kakiko/dict/internal/tool"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const (
	alt     = false
	failure = 1
)

var runeTable map[rune]uint64

type Cands []string

func (c Cands) Len() int {
	return len(c)
}

func (c Cands) Swap(i, j int) {
	c[i], c[j] = c[j], c[i]
}

func (c Cands) Less(i, j int) bool {
	iRunes := []rune{}
	for _, r := range c[i] {
		if !tool.IsKanaRune(r) {
			iRunes = append(iRunes, r)
		}
	}

	jRunes := []rune{}
	for _, r := range c[j] {
		if !tool.IsKanaRune(r) {
			jRunes = append(jRunes, r)
		}
	}

	if alt {
		if len(iRunes) < 1 && len(jRunes) < 1 {
			return c[i] < c[j]
		} else if len(iRunes) < 1 {
			return false
		} else if len(jRunes) < 1 {
			return true
		}

		var iSum float64
		for _, r := range iRunes {
			count := runeTable[r]
			if count < 1 {
				iSum += 1.0
			} else {
				iSum += math.Log(float64(count))
			}
		}
		iScore := iSum / float64(len(iRunes))

		var jSum float64
		for _, r := range jRunes {
			count := runeTable[r]
			if count < 1 {
				jSum += 1.0
			} else {
				jSum += math.Log(float64(count))
			}
		}
		jScore := jSum / float64(len(jRunes))

		if iScore == jScore {
			return c[i] < c[j]
		}
		return iScore > jScore
	} else {
		var iCount uint64
		var iScore float64
		if len(iRunes) > 0 {
			for _, r := range iRunes {
				iCount += runeTable[r]
			}
			iScore /= float64(len(iRunes))
		}

		var jCount uint64
		var jScore float64
		if len(jRunes) > 0 {
			for _, r := range jRunes {
				jCount += runeTable[r]
			}
			jScore /= float64(len(jRunes))
		}

		if iCount == jCount {
			return c[i] < c[j]
		}
		return iCount > jCount
	}
}

func sortSeq(seq string) (string, error) {
	cands, err := dict.ParseSeq(seq)
	if err != nil {
		return "", err
	}
	uniq := map[string]struct{}{}
	for _, cand := range cands {
		uniq[cand] = struct{}{}
	}
	list := Cands{}
	for c := range uniq {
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

func realMain() (totalErr error) {
	runeTable = map[rune]uint64{}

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
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "\t")
		if len(parts) != 2 {
			return fmt.Errorf("invalid rune count format")
		}

		runes := []rune(parts[0])

		count, err := strconv.ParseUint(parts[1], 10, 64)
		if err != nil {
			return err
		}

		runeTable[runes[0]] = count
	}
	if err = scanner.Err(); err != nil {
		return err
	}

	table := map[string]string{}

	if err = dict.Load(os.Stdin, table); err != nil {
		return err
	}

	for reading, seq := range table {
		table[reading], err = sortSeq(seq)
		if err != nil {
			return err
		}
	}

	dict.Save(os.Stdout, table)

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
