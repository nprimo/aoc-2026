package day03

import "testing"

func TestPart1(t *testing.T) {
	testCases := []struct {
		in  string
		out int
	}{
		{`#...#
.....
.....
.....
#...#`, 1},
		{`.#..#
.....
.....
.#..#
.....`, 1},
		{`.....
.....
.##..
.##..
.....`, 1},
		{`#.###
.##.#
##.##
.#.#.
.##.#
`, 1},
		{`#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{`#####
#####
#####
#####
#####`, 30},
	}

	for i, tc := range testCases {
		t.Run("", func(t *testing.T) {
			got := Part1(tc.in)
			if got != tc.out {
				t.Errorf("\ni: %d\ngot: %d\nexp: %d\n",
					i, got, tc.out)
			}
		})
	}
}
