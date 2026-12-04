package day03

import (
	"fmt"
	"strings"
)

type Point struct {
	X, Y int
}

func Part1(in string) int {
	in = strings.Trim(in, "\n")

	rows := strings.Split(in, "\n")
	maxRow := len(rows)
	// assume all rows same len
	maxCol := len(rows[0])

	fmt.Printf("%d, %d\n", maxCol, maxRow)

	points := []Point{}
	for y, row := range rows {
		for x, val := range row {
			if val == '#' {
				points = append(points, Point{x, y})
			}
		}
	}

	count := 0
	for _, p1 := range points {
		for _, p2 := range points {
			// points must be unique
			if p1.X == p2.X && p1.Y == p2.Y {
				continue
			}
			// p1 must be on the left of p2
			if p1.X > p2.X {
				continue
			}
			// must be on same line - not true for part 2
			if p1.Y != p2.Y {
				continue
			}
			fmt.Printf("p1: %+v-p2: %v\n", p1, p2)

			// way to calculate this not true anymore -> must be more "generic"
			p3 := Point{
				X: p1.X,
				Y: p1.Y + (p2.X - p1.X),
			}

			p4 := Point{
				X: p2.X,
				Y: p2.Y + (p2.X - p1.X),
			}

			if isIn(p3, points) && isIn(p4, points) {
				fmt.Printf("p3: %+v\np4: %v\n", p3, p4)
				count++
			}
		}
	}
	return count
}

func isIn(check Point, points []Point) bool {
	for _, p := range points {
		if p.X == check.X && p.Y == check.Y {
			return true
		}
	}
	return false
}
