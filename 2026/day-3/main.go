package main

import (
	"strings"

	"github.com/kyledickey/adventofcode/2026/utils"
)

func main() {
	utils.ParseFlags()
	p := utils.GetPart()

	i := utils.ReadFile("../../inputs/2026/day-3/input.txt")
	utils.Output(day3(i, p))
}

func day3(input string, part int) int {
	var grid [][]string
	for _, row := range strings.Split(strings.TrimSpace(input), "\n") {
		grid = append(grid, strings.Split(row, ""))
	}
	h, w := len(grid), len(grid[0])

	isTree := func(r, c int) bool {
		if r < 0 || r >= h || c < 0 || c >= w {
			return false
		}
		return grid[r][c] == "#"
	}
	maxDr := 0
	if part == 2 {
		maxDr = h - 1
	}

	count := 0

	for r := range h - 1 {
		for c := range w - 1 {
			if !isTree(r, c) {
				continue
			}
			for dr := range maxDr + 1 {
				if r+dr >= h {
					break
				}
				for dc := 1; dc < w; dc++ {
					if c+dc >= w {
						break
					}
					if r+dc >= h {
						break
					}
					if !isTree(r+dr, c+dc) {
						continue
					}
					if isTree(r+dc, c-dr) && isTree(r+dr+dc, c+dc-dr) {
						count++
					}
				}
			}
		}
	}

	return count
}
