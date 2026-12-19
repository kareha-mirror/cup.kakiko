package main

import (
	"fmt"
	"os"

	"tea.kareha.org/cup/kakiko/internal/skk/dict"
)

func main() {
	first := true

	totalAriReadings := 0
	totalNashiReadings := 0
	totalAriCands := 0
	totalNashiCands := 0
	totalSumReadings := 0
	totalSumCands := 0

	for _, path := range os.Args[1:] {
		m := map[string]string{}

		r, err := os.Open(path)
		if err != nil {
			fatal(err)
		}
		defer r.Close()

		err = dict.Load(r, m)
		if err != nil {
			fatal(err)
		}

		ariReadings := 0
		nashiReadings := 0
		ariCands := 0
		nashiCands := 0
		for reading, cands := range m {
			candList, err := dict.ParseSeq(cands)
			if err != nil {
				fmt.Fprintf(
					os.Stderr, "[warn]%v: reading=%s, cands=%s\n",
					err, reading, cands,
				)
			}
			h := reading[0]
			c := reading[len(reading)-1]
			if (h < 'a' || h > 'z') && (c >= 'a' && c <= 'z') {
				ariReadings++
				ariCands += len(candList)
			} else {
				nashiReadings++
				nashiCands += len(candList)
			}
		}
		sumReadings := ariReadings + nashiReadings
		sumCands := ariCands + nashiCands

		totalAriReadings += ariReadings
		totalNashiReadings += nashiReadings
		totalAriCands += ariCands
		totalNashiCands += nashiCands
		totalSumReadings += sumReadings
		totalSumCands += sumCands

		if !first {
			fmt.Printf("\n")
		}
		first = false

		fmt.Printf("%s\n", path)
		fmt.Printf("  okuri        ari     nashi       kei\n")
		fmt.Printf("  midashi  %7d + %7d = %7d\n", ariReadings, nashiReadings, sumReadings)
		fmt.Printf("  kouho    %7d + %7d = %7d\n", ariCands, nashiCands, sumCands)
	}

	if len(os.Args) > 2 {
		if !first {
			fmt.Printf("\n")
		}
		first = false

		fmt.Printf("%s\n", "(total)")
		fmt.Printf("  okuri        ari     nashi       kei\n")
		fmt.Printf("  midashi  %7d + %7d = %7d\n", totalAriReadings, totalNashiReadings, totalSumReadings)
		fmt.Printf("  kouho    %7d + %7d = %7d\n", totalAriCands, totalNashiCands, totalSumCands)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
