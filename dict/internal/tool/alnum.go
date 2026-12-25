package tool

import "strings"

func NormalizeAlnum(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case '０' <= r && r <= '９', 'Ａ' <= r && r <= 'Ｚ', 'ａ' <= r && r <= 'ｚ':
			return r - 0xfee0
		default:
			return r
		}
	}, s)
}
