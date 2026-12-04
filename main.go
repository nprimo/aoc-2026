package main

import (
	"nprimo/aoc-2026/day01"
	"nprimo/aoc-2026/day02"
	"nprimo/aoc-2026/day03"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		panic("run with one arg")
	}

	switch os.Args[1] {
	case "day1":
		raw, err := os.ReadFile("./day01/input.txt")
		if err != nil {
			panic(err)
		}
		println(day01.Part1(string(raw)))
		println(day01.Part2(string(raw)))
	case "day2":
		raw, err := os.ReadFile("./day02/input.txt")
		if err != nil {
			panic(err)
		}
		println(day02.Part1(string(raw)))
		println(day02.Part2(string(raw)))
	case "day3":
		raw, err := os.ReadFile("./day03/input.txt")
		if err != nil {
			panic(err)
		}
		println(day03.Part1(string(raw)))
	}
}
