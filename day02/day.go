package day02

import (
	"fmt"
	"strings"
)

const pattern = "roygbv"

// facts
// - the previous letter is the next "curr position"
// -

func Part1(in string) int {
	distance := 0
	lastPos := "r"
	for _, c := range strings.Split(in, "") {
		currIndex := strings.Index(pattern, c)
		if currIndex == -1 {
			continue
		}
		fmt.Printf("letter: %s - %d\n", c, currIndex)
		lastIndex := strings.Index(pattern, lastPos)

		step := currIndex - lastIndex
		// same letter -> need to go to the next one
		if step == 0 {
			step = 6
		// needs to move
		} else if step < 0 {
			println("here")
			step = len(pattern) + step
		}
		distance += step
		fmt.Printf("- step %d\n", step)

		lastPos = c
	}
	return distance
}
