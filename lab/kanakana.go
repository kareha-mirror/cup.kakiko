package main

import (
	"fmt"
)

func main() {
	fmt.Println("var toKata = map[rune]rune{")
	for r := 0x3040; r <= 0x309f; r++ {
		k := r + 0x60
		fmt.Printf("\t%q: %q,\n", r, k)
	}
	fmt.Println("}")
}
