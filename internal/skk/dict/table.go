package dict

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

func IsValidReading(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if unicode.Is(unicode.Hiragana, r) {
			continue
		}
		if r == 'ー' {
			continue
		}
		if r >= 0x21 && r <= 0x7e { // space is excluded
			continue
		}
		return false
	}
	return true
}

func Escape(s string) string {
	buf := strings.Builder{}
	for _, r := range s {
		if r == '\\' || r == '/' {
			buf.WriteRune('\\')
		}
		buf.WriteRune(r)
	}
	return buf.String()
}

func ParseSeq(seq string) ([]string, error) {
	cands := make([]string, 0, 2)
	buf := strings.Builder{}
	inside := false
	esc := false

	for _, r := range seq {
		if esc {
			if r == '\\' || r == '/' {
				buf.WriteRune(r)
			} else {
				return nil, fmt.Errorf("invalid escape")
			}
			esc = false
		} else if r == '\\' {
			esc = true
		} else {
			if r == '/' {
				if inside {
					if buf.Len() < 1 {
						return nil, fmt.Errorf("empty cand")
					}
					cands = append(cands, buf.String())
					buf.Reset()
				} else {
					inside = true
				}
			} else {
				buf.WriteRune(r)
			}
		}
	}
	if buf.Len() > 0 {
		return nil, fmt.Errorf("open end")
	}

	if len(cands) < 1 {
		return nil, fmt.Errorf("no cands")
	}
	return cands, nil
}

func uniqSeq(seq string, sorting bool) (string, error) {
	cands, err := ParseSeq(seq)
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
		buf.WriteString(Escape(word))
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
