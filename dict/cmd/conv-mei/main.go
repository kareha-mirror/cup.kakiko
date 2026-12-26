package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"tea.kareha.org/cup/kakiko/dict/internal/tool"
	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

type Name struct {
	Cand  string
	Count int
}

type Order []Name

func (o Order) Len() int {
	return len(o)
}

func (o Order) Swap(i, j int) {
	o[i], o[j] = o[j], o[i]
}

func (o Order) Less(i, j int) bool {
	if o[i].Count == o[j].Count {
		return o[i].Cand < o[j].Cand
	}
	return o[i].Count > o[j].Count
}

func realMain() (totalErr error) {
	var limit int

	flag.IntVar(&limit, "limit", 0, "limit count of cands")
	flag.Parse()

	in, err := os.Open(flag.Args()[0])
	if err != nil {
		return err
	}
	defer func() {
		if err := in.Close(); err != nil {
			totalErr = errors.Join(totalErr, err)
		}
	}()

	scanner := bufio.NewScanner(in)

	if !scanner.Scan() {
		return fmt.Errorf("no headings")
	}
	_ = scanner.Text()

	var list []string

	for scanner.Scan() {
		line := scanner.Text()
		cols := strings.Split(line, ",")
		if len(cols) <= 3 {
			continue
		}
		reading := cols[1]
		cands := cols[3]
		if reading == "" || cands == "" {
			continue
		}

		reading = kana.KataToHira(reading)

		if !dict.IsValidReading(reading) {
			continue
		}

		candList := strings.Split(cands, "/")
		names := []Name{}

		for _, cand := range candList {
			if cand == reading {
				continue
			}

			parts := strings.Split(cand, ":")
			if len(parts) < 2 {
				continue
			}

			count, err := strconv.ParseUint(parts[1], 10, 32)
			if err != nil {
				return err
			}

			name := Name{
				Cand:  parts[0],
				Count: int(count),
			}
			names = append(names, name)
		}

		sort.Sort(Order(names))
		i := 0
		for _, item := range names {
			if limit > 0 && i > limit {
				break
			}
			list = tool.AppendEntry(list, reading, item.Cand)
			i++
		}
	}

	if err = scanner.Err(); err != nil {
		return err
	}

	if err = tool.Write(os.Stdout, list); err != nil {
		return err
	}

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
