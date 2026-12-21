package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
)

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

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
	return a[i].Count < a[j].Count
}

func main() {
	annot, err := regexp.Compile("［＃.*?］")
	if err != nil {
		fatal(err)
	}
	ruby, err := regexp.Compile("《.*?》")
	if err != nil {
		fatal(err)
	}

	m := map[rune]uint64{}

	for _, path := range os.Args[1:] {
		in, err := os.Open(path)
		if err != nil {
			fatal(err)
		}
		defer in.Close()

		scanner := bufio.NewScanner(in)
		writer := bufio.NewWriter(os.Stdout)
		defer writer.Flush()

		lineCount := 0
		head := false
		blankCount := 0

		for scanner.Scan() {
			line := scanner.Text()
			lineCount++

			if lineCount == 2 {
				continue
			}

			if !head && line == "--------" {
				head = true
				continue
			}
			if head && line == "--------" {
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
				m[r]++
			}

			/*
				_, err = writer.WriteString(line + "\n")
				if err != nil {
					fatal(err)
				}
			*/
		}
	}

	stat := []Count{}
	for r, count := range m {
		stat = append(stat, Count{Rune: r, Count: count})
	}

	sort.Sort(Stat(stat))
	for _, c := range stat {
		fmt.Println(c)
	}
}
