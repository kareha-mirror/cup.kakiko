package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

type Designated struct {
	Reading string
	Cand    string
}

var designated = []Designated{
	{"さっぽろし", "札幌市"},
	{"せんだいし", "仙台市"},
	{"さいたまし", "さいたま市"},
	{"ちばし", "千葉市"},
	{"よこはまし", "横浜市"},
	{"かわさきし", "川崎市"},
	{"さがみはらし", "相模原市"},
	{"にいがたし", "新潟市"},
	{"しずおかし", "静岡市"},
	{"はままつし", "浜松市"},
	{"なごやし", "名古屋市"},
	{"きょうとし", "京都市"},
	{"おおさかし", "大阪市"},
	{"さかいし", "堺市"},
	{"こうべし", "神戸市"},
	{"おかやまし", "岡山市"},
	{"ひろしまし", "広島市"},
	{"きたきゅうしゅうし", "北九州市"},
	{"ふくおかし", "福岡市"},
	{"くまもとし", "熊本市"},
}

func getDesignated(cand string) (Designated, bool) {
	for _, d := range designated {
		if strings.HasPrefix(cand, d.Cand) {
			return d, true
		}
	}
	return Designated{}, false
}

func appendEntry(list []string, reading, cand string) []string {
	if cand == reading {
		return list
	}
	return append(list, fmt.Sprintf("%s /%s/", reading, cand))
}

func appendGeneral(list []string, reading, cand string) []string {
	list = appendEntry(list, reading, cand)
	if strings.HasSuffix(cand, "市") {
		list = appendEntry(list,
			reading[:len(reading)-len("し")],
			cand[:len(cand)-len("市")],
		)
	} else if strings.HasSuffix(cand, "町") {
		if strings.HasSuffix(reading, "ちょう") {
			list = appendEntry(list,
				reading[:len(reading)-len("ちょう")],
				cand[:len(cand)-len("町")],
			)
		} else if strings.HasSuffix(reading, "まち") {
			list = appendEntry(list,
				reading[:len(reading)-len("まち")],
				cand[:len(cand)-len("町")],
			)
		}
	} else if strings.HasSuffix(cand, "村") {
		if len(reading)-len("むら") >= 0 {
			list = appendEntry(list,
				reading[:len(reading)-len("むら")],
				cand[:len(cand)-len("村")],
			)
		} else {
			list = appendEntry(list,
				reading,
				cand[:len(cand)-len("村")],
			)
		}
	}
	return list
}

func realMain() (totalErr error) {
	in, err := os.Open(os.Args[1])
	if err != nil {
		return err
	}
	defer func() {
		if err := in.Close(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()

	list := []string{}

	for _, d := range designated {
		list = appendEntry(list, d.Reading, d.Cand)
		if strings.HasSuffix(d.Cand, "市") {
			list = appendEntry(list,
				d.Reading[:len(d.Reading)-len("し")],
				d.Cand[:len(d.Cand)-len("市")],
			)
		}
	}

	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= 6 {
			continue
		}
		reading := cols[4]
		reading = strings.ReplaceAll(reading, "\"", "")
		reading = kana.KataToHira(reading)
		cand := cols[7]
		cand = strings.ReplaceAll(cand, "\"", "")

		if !dict.IsValidReading(reading) {
			continue
		}

		if strings.HasSuffix(cand, "区") {
			d, ok := getDesignated(cand)
			if ok {
				list = appendEntry(list,
					reading[len(d.Reading):],
					cand[len(d.Cand):],
				)
			}
		} else if strings.Contains(cand, "郡") && !strings.HasSuffix(cand, "市") {
			var readings []string
			if strings.Contains(cand, "群馬") {
				temp := strings.SplitAfterN(reading, "ぐんま", 2)
				readings = strings.SplitN(temp[1], "ぐん", 2)
				readings[0] = temp[0] + readings[0]
			} else {
				readings = strings.SplitN(reading, "ぐん", 2)
			}
			cands := strings.SplitN(cand, "郡", 2)
			list = appendEntry(list, readings[0]+"ぐん", cands[0]+"郡")
			list = appendEntry(list, readings[0], cands[0])
			if len(readings) > 1 && len(cands) > 1 {
				list = appendGeneral(list, readings[1], cands[1])
			}
		} else {
			list = appendGeneral(list, reading, cand)
		}
	}
	if err = scanner.Err(); err != nil {
		return err
	}

	uniq := map[string]struct{}{}
	for _, item := range list {
		uniq[item] = struct{}{}
	}
	results := []string{}
	for item := range uniq {
		results = append(results, item)
	}
	sort.Strings(results)

	writer := bufio.NewWriter(os.Stdout)
	defer func() {
		if err := writer.Flush(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()
	for _, result := range results {
		_, err := writer.WriteString(result + "\n")
		if err != nil {
			return err
		}
	}

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
