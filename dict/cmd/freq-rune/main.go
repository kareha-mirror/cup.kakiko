package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

const failure = 1

type Count struct {
	Rune  rune
	Count uint64
}

func (c Count) String() string {
	return fmt.Sprintf("%c\t%d", c.Rune, c.Count)
}

type Stat []Count

func (a Stat) Len() int      { return len(a) }
func (a Stat) Swap(i, j int) { a[i], a[j] = a[j], a[i] }
func (a Stat) Less(i, j int) bool {
	if a[i].Count == a[j].Count {
		return a[i].Rune < a[j].Rune
	}
	return a[i].Count > a[j].Count
}

func realMain() (totalErr error) {
	var dry bool

	flag.BoolVar(&dry, "dry", false, "dry run")
	flag.Parse()

	annot, err := regexp.Compile("［＃.*?］")
	if err != nil {
		return err
	}
	ruby, err := regexp.Compile("《.*?》")
	if err != nil {
		return err
	}

	runeCount := map[rune]uint64{}

	for _, path := range flag.Args() {
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() {
			if err := in.Close(); err != nil {
				totalErr = errors.Join(totalErr, err)
			}
		}()

		scanner := bufio.NewScanner(in)
		writer := bufio.NewWriter(os.Stdout)
		defer func() {
			if err := writer.Flush(); err != nil {
				totalErr = errors.Join(totalErr, err)
			}
		}()

		lineCount := 0
		head := false
		blankCount := 0

		for scanner.Scan() {
			line := scanner.Text()
			lineCount++

			if lineCount == 2 {
				continue
			}

			if !head && strings.HasPrefix(line, "--------") {
				head = true
				continue
			}
			if head && strings.HasPrefix(line, "--------") {
				head = false
				continue
			}
			if head {
				continue
			}

			if line == "" {
				blankCount++
				if blankCount >= 3 {
					break
				}
			} else {
				blankCount = 0
			}

			line = annot.ReplaceAllString(line, "")
			line = ruby.ReplaceAllString(line, "")

			for _, r := range line {
				runeCount[r]++
			}

			if dry {
				_, err = writer.WriteString(line + "\n")
				if err != nil {
					return err
				}
			}
		}
	}

	if !dry {
		countList := []Count{}
		for r, count := range runeCount {
			countList = append(countList, Count{Rune: r, Count: count})
		}

		sort.Sort(Stat(countList))
		for _, countItem := range countList {
			fmt.Println(countItem)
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
