package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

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

	remove, err := regexp.Compile("（.*?）")
	if err != nil {
		return err
	}
	reject, err := regexp.Compile("０|１|２|３|４|５|６|７|８|９")
	if err != nil {
		return err
	}

	list := []string{}
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= 6 {
			continue
		}
		reading := cols[5]
		if reject.MatchString(reading) {
			continue
		}
		reading = strings.ReplaceAll(reading, "\"", "")
		reading = remove.ReplaceAllString(reading, "")
		reading = kana.KataToHira(reading)

		if !dict.IsValidReading(reading) {
			continue
		}

		cand := cols[8]
		if reject.MatchString(cand) {
			continue
		}
		cand = strings.ReplaceAll(cand, "\"", "")
		cand = remove.ReplaceAllString(cand, "")

		list = appendGeneral(list, reading, cand)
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
