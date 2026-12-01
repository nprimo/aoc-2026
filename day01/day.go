package day01

import (
	"sort"
	"strconv"
	"strings"
)

type Count struct {
	Val   int
	Count int
}

type ByCount []Count

func (b ByCount) Len() int           { return len(b) }
func (b ByCount) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }
func (b ByCount) Less(i, j int) bool { return b[i].Count < b[j].Count }

func Part1(in string) int {
	in = strings.Trim(in, "\n")
	lines := strings.Split(in, "\n")
	counterMap := make(map[string]int)
	for _, l := range lines {
		counterMap[l] = counterMap[l] + 1
	}
	counter := []Count{}
	for val, count := range counterMap {
		valNum, err := strconv.Atoi(val)
		if err != nil {
			panic(err)
		}
		counter = append(counter, Count{Val: valNum, Count: count})
	}

	sort.Sort(ByCount(counter))

	return counter[len(counter)-1].Val * counter[len(counter)-2].Val * counter[len(counter)-3].Val
}

func Part2(in string) int {
	in = strings.Trim(in, "\n")
	lines := strings.Split(in, "\n")
	counterMap := make(map[string]int)
	for _, l := range lines {
		counterMap[l] = counterMap[l] + 1
	}
	counter := []Count{}
	for val, count := range counterMap {
		valNum, err := strconv.Atoi(val)
		if err != nil {
			panic(err)
		}
		counter = append(counter, Count{Val: valNum, Count: count})
	}

	sort.Sort(ByCount(counter))

	return counter[0].Val * counter[1].Val * counter[2].Val
}
