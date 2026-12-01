package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/kyledickey/adventofcode/2026/utils"
)

func main() {
	utils.ParseFlags()
	p := utils.GetPart()

	i := utils.ReadFile("../../inputs/2026/day-1/input.txt")
	utils.Output(day1(i, p))
}

type freq struct {
	id    string
	count int
}

func day1(input string, part int) int {
	ids := strings.Split(input, "\n")
	counts := make(map[string]int, len(ids)/2)
	for _, id := range ids {
		counts[id]++
	}
	freqs := make([]freq, 0, len(counts))
	for id, count := range counts {
		freqs = append(freqs, freq{id, count})
	}
	if part == 1 {
		// desc
		slices.SortFunc(freqs, func(a, b freq) int {
			if n := cmp.Compare(b.count, a.count); n != 0 {
				return n
			}
			return cmp.Compare(a.id, b.id)
		})
	} else {
		// asc
		slices.SortFunc(freqs, func(a, b freq) int {
			if n := cmp.Compare(a.count, b.count); n != 0 {
				return n
			}
			return cmp.Compare(b.id, a.id)
		})
	}

	a, _ := strconv.Atoi(freqs[0].id)
	b, _ := strconv.Atoi(freqs[1].id)
	c, _ := strconv.Atoi(freqs[2].id)
	return a * b * c
}
