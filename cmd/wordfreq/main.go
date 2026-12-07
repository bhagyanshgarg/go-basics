package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: wordfreq <file>")
		os.Exit(1)
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("error reading file:", err)
		os.Exit(1)
	}

	counts := make(map[string]int)
	for _, w := range strings.Fields(strings.ToLower(string(data))) {
		w = strings.Trim(w, ".,;:!?\"'()[]")
		if w != "" {
			counts[w]++
		}
	}

	words := make([]string, 0, len(counts))
	for w := range counts {
		words = append(words, w)
	}
	slices.SortFunc(words, func(a, b string) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})

	for _, w := range words[:min(10, len(words))] {
		fmt.Printf("%-12s %d\n", w, counts[w])
	}
}
