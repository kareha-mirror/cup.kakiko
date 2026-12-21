package main

import (
	"errors"
	"fmt"
	"os"

	"tea.kareha.org/cup/kakiko/internal/kana"
	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

const failure = 1

func isKanaString(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !kana.IsKana(r) {
			return false
		}
	}
	return true
}

func realMain() (totalErr error) {
	first := true

	totalAriReadings := 0
	totalNasiReadings := 0
	totalAriCands := 0
	totalNasiCands := 0

	for _, path := range os.Args[1:] {
		table := map[string]string{}

		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() {
			if err := in.Close(); err != nil {
				totalErr = errors.Join(totalErr, err)
			}
		}()

		if err = dict.Load(in, table); err != nil {
			return err
		}

		ariReadings := 0
		nasiReadings := 0
		ariCands := 0
		nasiCands := 0
		for reading, cands := range table {
			candList, err := dict.ParseSeq(cands)
			if err != nil {
				fmt.Fprintf(
					os.Stderr, "[warn]%v: reading=%s, cands=%s\n",
					err, reading, cands,
				)
			}
			if len(reading) < 1 {
				continue
			}
			c := reading[len(reading)-1]
			if (c >= 'a' && c <= 'z') && isKanaString(reading[:len(reading)-1]) {
				ariReadings++
				ariCands += len(candList)
			} else {
				nasiReadings++
				nasiCands += len(candList)
			}
		}
		sumReadings := ariReadings + nasiReadings
		sumCands := ariCands + nasiCands

		totalAriReadings += ariReadings
		totalNasiReadings += nasiReadings
		totalAriCands += ariCands
		totalNasiCands += nasiCands

		if !first {
			fmt.Printf("\n")
		}
		first = false

		fmt.Printf("%s\n", path)
		fmt.Printf("   okuri      ari      nasi       kei\n")
		fmt.Printf(
			"  midasi  %7d + %7d = %7d\n",
			ariReadings, nasiReadings, sumReadings,
		)
		fmt.Printf("   kouho  %7d + %7d = %7d\n", ariCands, nasiCands, sumCands)
	}

	if len(os.Args) > 2 {
		if !first {
			fmt.Printf("\n")
		}
		first = false

		totalSumReadings := totalAriReadings + totalNasiReadings
		totalSumCands := totalAriCands + totalNasiCands

		fmt.Printf("%s\n", "(total)")
		fmt.Printf("   okuri      ari      nasi       kei\n")
		fmt.Printf(
			"  midasi  %7d + %7d = %7d\n",
			totalAriReadings, totalNasiReadings, totalSumReadings,
		)
		fmt.Printf(
			"   kouho  %7d + %7d = %7d\n",
			totalAriCands, totalNasiCands, totalSumCands,
		)
	}

	return totalErr
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(failure)
	}
}
