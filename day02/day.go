package day02

import (
	"strings"
)

const pattern = "roygbv"

func Part1(in string) int {
	distance := 0
	lastPos := "r"
	for _, c := range strings.Split(in, "") {
		currIndex := strings.Index(pattern, c)
		if currIndex == -1 {
			continue
		}
		// fmt.Printf("letter: %s - %d\n", c, currIndex)
		lastIndex := strings.Index(pattern, lastPos)

		distance += stepLen(currIndex, lastIndex)

		lastPos = c
	}
	return distance
}

func stepLen(nextPos, currPos int) int {
	step := nextPos - currPos
	if step == 0 {
		step = len(pattern)
	} else if step < 0 {
		step = len(pattern) + step
	}
	return step
}

func Part2(in string) int {
	in = strings.Trim(in, "\n")
	counter := make(map[string]int)
	for _, c := range strings.Split(in, "") {
		counter[c] += 1
	}
	// fmt.Printf("counter: %+v\n", counter)

	// starts with red
	// then reverse
	lastSeen := "r"
	distance := counter[lastSeen] * len(pattern)
	letters := strings.Split(pattern, "")
	for i := 1; i < len(letters); i++ {
		curr := pattern[len(letters)-i]
		// fmt.Printf("current letter: %s\n", string(curr))
		count := counter[string(curr)]
		if count > 0 {
			lastIndex := strings.Index(pattern, lastSeen)
			currIndex := strings.Index(pattern, string(curr))

			step := stepLen(currIndex, lastIndex)
			// fmt.Printf("- step: %d - %d -> %d\n", step, lastIndex, currIndex)
			distance += (count-1)*len(pattern) + step

			// fmt.Printf("- lastSeen: %s - %d\n", lastSeen, count)
			// fmt.Printf("- distance: %d\n", distance)
			lastSeen = string(curr)
		}
	}

	return distance
}
