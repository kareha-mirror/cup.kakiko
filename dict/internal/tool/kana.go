package tool

import "unicode"

func SplitOkuri(s string) (string, string) {
	if s == "" {
		return "", ""
	}

	runes := []rune(s)
	i := len(runes)
	for i > 0 {
		i--
		if !unicode.Is(unicode.Hiragana, runes[i]) {
			break
		}
	}
	return string(runes[:i+1]), string(runes[i+1:])
}

func Consonant(r rune) rune {
	switch r {
	case 'ぁ', 'ァ', 'あ', 'ア':
		return 'a'
	case 'ぃ', 'ィ', 'い', 'イ':
		return 'i'
	case 'ぅ', 'ゥ', 'う', 'ウ':
		return 'u'
	case 'ぇ', 'ェ', 'え', 'エ':
		return 'e'
	case 'ぉ', 'ォ', 'お', 'オ':
		return 'o'
	case 'か', 'カ', 'き', 'キ', 'く', 'ク', 'け', 'ケ', 'こ', 'コ':
		return 'k'
	case 'が', 'ガ', 'ぎ', 'ギ', 'ぐ', 'グ', 'げ', 'ゲ', 'ご', 'ゴ':
		return 'g'
	case 'さ', 'サ', 'し', 'シ', 'す', 'ス', 'せ', 'セ', 'そ', 'ソ':
		return 's'
	case 'ざ', 'ザ', 'じ', 'ジ', 'ず', 'ズ', 'ぜ', 'ゼ', 'ぞ', 'ゾ':
		return 'z'
	case 'た', 'タ', 'ち', 'チ', 'っ', 'ッ', 'つ', 'ツ', 'て', 'テ', 'と', 'ト':
		return 't'
	case 'だ', 'ダ', 'ぢ', 'ヂ', 'づ', 'ヅ', 'で', 'デ', 'ど', 'ド':
		return 'd'
	case 'な', 'ナ', 'に', 'ニ', 'ぬ', 'ヌ', 'ね', 'ネ', 'の', 'ノ':
		return 'n'
	case 'は', 'ハ', 'ひ', 'ヒ', 'ふ', 'フ', 'へ', 'ヘ', 'ほ', 'ホ':
		return 'h'
	case 'ば', 'バ', 'び', 'ビ', 'ぶ', 'ブ', 'べ', 'ベ', 'ぼ', 'ボ':
		return 'b'
	case 'ぱ', 'パ', 'ぴ', 'ピ', 'ぷ', 'プ', 'ぺ', 'ペ', 'ぽ', 'ポ':
		return 'p'
	case 'ま', 'マ', 'み', 'ミ', 'む', 'ム', 'め', 'メ', 'も', 'モ':
		return 'm'
	case 'ゃ', 'ャ', 'や', 'ヤ', 'ゅ', 'ュ', 'ゆ', 'ユ', 'ょ', 'ョ', 'よ', 'ヨ':
		return 'y'
	case 'ら', 'ラ', 'り', 'リ', 'る', 'ル', 'れ', 'レ', 'ろ', 'ロ':
		return 'r'
	case 'ゎ', 'ヮ', 'わ', 'ワ', 'ゐ', 'ヰ', 'ゑ', 'ヱ', 'を', 'ヲ':
		return 'w'
	case 'ん', 'ン':
		return 'n'
	case 'ゔ', 'ヴ':
		return 'v'
	case 'ゕ', 'ヵ', 'ゖ', 'ヶ':
		return 'k'
	default:
		return 'X'
	}
}

func SplitHead(s string) (string, string) {
	if s == "" {
		return "", ""
	}

	runes := []rune(s)
	i := 0
	for ; i < len(runes); i++ {
		if unicode.Is(unicode.Hiragana, runes[i]) {
			break
		}
	}
	return string(runes[:i]), string(runes[i:])
}

func IsKanaRune(r rune) bool {
	if unicode.Is(unicode.Hiragana, r) {
		return true
	}
	if unicode.Is(unicode.Katakana, r) {
		return true
	}
	return r == 'ー'
}

func IsKana(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !IsKanaRune(r) {
			return false
		}
	}
	return true
}
