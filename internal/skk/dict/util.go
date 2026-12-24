package dict

import (
	"fmt"
	"strings"
	"unicode"
)

func ParseSeq(seq string) ([]string, error) {
	cands := make([]string, 0)
	buf := strings.Builder{}
	esc := false

	flush := func() {
		if buf.Len() > 0 {
			cands = append(cands, buf.String())
			buf.Reset()
		}
	}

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
				flush()
			} else {
				buf.WriteRune(r)
			}
		}
	}
	flush()

	return cands, nil
}

func Escape(s string) string {
	buf := []rune{}
	for _, r := range s {
		if r == '\\' || r == '/' {
			buf = append(buf, '\\')
		}
		buf = append(buf, r)
	}
	return string(buf)
}

func IsValidReading(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hiragana, r) {
			continue
		}
		if r == 'ー' {
			continue
		}
		if r >= 0x21 && r <= 0x7e {
			continue
		}
		return false
	}
	return true
}

func removeElem(list []string, elem string) []string {
	for i, s := range list {
		if s == elem {
			n := []string{}
			n = append(n, list[:i]...)
			if i+1 < len(list) {
				n = append(n, list[i+1:]...)
			}
			return n
		}
	}
	return list
}
