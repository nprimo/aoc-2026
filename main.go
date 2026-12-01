package main

import (
	"nprimo/aoc-2026/day01"
	"os"
)

func main() {
	raw, err := os.ReadFile("./day01/input.txt")
	if err != nil {
		panic(err)
	}

	println(day01.Part1(string(raw)))
	println(day01.Part2(string(raw)))
}
