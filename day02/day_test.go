package day02

import (
	"testing"
)

func TestPart1(t *testing.T) {
	cases := []struct {
		in  string
		out int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for i, tc := range cases {
		t.Run("", func(t *testing.T) {
			got := Part1(tc.in)
			if got != tc.out {
				t.Errorf("test case %d\ngot: %d\nexp: %d\n",
					i, got, tc.out)
			}
		})
	}
}
