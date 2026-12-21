package kana

import "unicode"

var toKata = map[rune]rune{
	// '\u3040': '゠',
	'ぁ': 'ァ',
	'あ': 'ア',
	'ぃ': 'ィ',
	'い': 'イ',
	'ぅ': 'ゥ',
	'う': 'ウ',
	'ぇ': 'ェ',
	'え': 'エ',
	'ぉ': 'ォ',
	'お': 'オ',
	'か': 'カ',
	'が': 'ガ',
	'き': 'キ',
	'ぎ': 'ギ',
	'く': 'ク',
	'ぐ': 'グ',
	'け': 'ケ',
	'げ': 'ゲ',
	'こ': 'コ',
	'ご': 'ゴ',
	'さ': 'サ',
	'ざ': 'ザ',
	'し': 'シ',
	'じ': 'ジ',
	'す': 'ス',
	'ず': 'ズ',
	'せ': 'セ',
	'ぜ': 'ゼ',
	'そ': 'ソ',
	'ぞ': 'ゾ',
	'た': 'タ',
	'だ': 'ダ',
	'ち': 'チ',
	'ぢ': 'ヂ',
	'っ': 'ッ',
	'つ': 'ツ',
	'づ': 'ヅ',
	'て': 'テ',
	'で': 'デ',
	'と': 'ト',
	'ど': 'ド',
	'な': 'ナ',
	'に': 'ニ',
	'ぬ': 'ヌ',
	'ね': 'ネ',
	'の': 'ノ',
	'は': 'ハ',
	'ば': 'バ',
	'ぱ': 'パ',
	'ひ': 'ヒ',
	'び': 'ビ',
	'ぴ': 'ピ',
	'ふ': 'フ',
	'ぶ': 'ブ',
	'ぷ': 'プ',
	'へ': 'ヘ',
	'べ': 'ベ',
	'ぺ': 'ペ',
	'ほ': 'ホ',
	'ぼ': 'ボ',
	'ぽ': 'ポ',
	'ま': 'マ',
	'み': 'ミ',
	'む': 'ム',
	'め': 'メ',
	'も': 'モ',
	'ゃ': 'ャ',
	'や': 'ヤ',
	'ゅ': 'ュ',
	'ゆ': 'ユ',
	'ょ': 'ョ',
	'よ': 'ヨ',
	'ら': 'ラ',
	'り': 'リ',
	'る': 'ル',
	'れ': 'レ',
	'ろ': 'ロ',
	'ゎ': 'ヮ',
	'わ': 'ワ',
	'ゐ': 'ヰ',
	'ゑ': 'ヱ',
	'を': 'ヲ',
	'ん': 'ン',
	'ゔ': 'ヴ',
	'ゕ': 'ヵ',
	'ゖ': 'ヶ',
	// '\u3097': 'ヷ',
	// '\u3098': 'ヸ',
	// '゙': 'ヹ',
	// '゚': 'ヺ',
	// '゛': '・',
	// '゜': 'ー',
	'ゝ': 'ヽ',
	'ゞ': 'ヾ',
	// 'ゟ': 'ヿ',
}

var toHira = map[rune]rune{}

func init() {
	for h, k := range toKata {
		toHira[k] = h
	}
}

func HiraToKata(s string) string {
	var out []rune

	for _, r := range s {
		k, ok := toKata[r]
		if ok {
			r = k
		}
		out = append(out, r)
	}

	return string(out)
}

func KataToHira(s string) string {
	var out []rune

	for _, r := range s {
		h, ok := toHira[r]
		if ok {
			r = h
		}
		out = append(out, r)
	}

	return string(out)
}

func isHira(r rune) bool {
	return unicode.Is(unicode.Hiragana, r)
}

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

func IsKana(r rune) bool {
	if unicode.Is(unicode.Hiragana, r) {
		return true
	}
	if unicode.Is(unicode.Katakana, r) {
		return true
	}
	return r == 'ー'
}
