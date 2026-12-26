package tool

import (
	"sort"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func uniqSeq(seq string, sorting bool) (string, error) {
	cands, err := dict.ParseSeq(seq)
	if err != nil {
		return "", err
	}

	uniq := map[string]struct{}{}
	list := []string{}
	for _, cand := range cands {
		_, ok := uniq[cand]
		if ok {
			continue
		}
		uniq[cand] = struct{}{}
		list = append(list, cand)
	}

	if sorting {
		sort.Strings(list)
	}

	buf := strings.Builder{}
	for _, word := range list {
		buf.WriteRune('/')
		buf.WriteString(dict.Escape(word))
	}
	buf.WriteRune('/')
	return buf.String(), nil
}

func Uniq(table map[string]string) error {
	for reading, seq := range table {
		uniq, err := uniqSeq(seq, false)
		if err != nil {
			return err
		}
		table[reading] = uniq
	}
	return nil
}

func Sort(table map[string]string) error {
	for reading, seq := range table {
		sorted, err := uniqSeq(seq, true)
		if err != nil {
			return err
		}
		table[reading] = sorted
	}
	return nil
}
