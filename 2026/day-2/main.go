package main

import (
	"strings"

	"github.com/kyledickey/adventofcode/2026/utils"
)

func main() {
	utils.ParseFlags()
	p := utils.GetPart()

	i := utils.ReadFile("../../inputs/2026/day-2/input.txt")
	utils.Output(day2(i, p))
}

// modulo math is so nice

func day2(input string, part int) int {
	curPos := 0
	dist := 0
	maxOffset := 0

	keys := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	for _, op := range strings.Split(input, "") {
		if part == 1 {
			val := keys[op]
			dist += ((val - curPos + 5) % 6) + 1
			curPos = val
		} else {
			maxOffset = max(maxOffset, (6-keys[op])%6)
		}
	}

	if part == 1 {
		return dist
	}

	return (len(input) * 6) - maxOffset
}
