package dict

import (
	"fmt"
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
