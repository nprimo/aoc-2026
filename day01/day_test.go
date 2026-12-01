package day01

import "testing"

const in = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestPart1(t *testing.T) {

	expected := 186276
	got := Part1(in)

	if got != expected {
		t.Errorf("\ngot: %d\nexp: %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	got := Part2(in)
	expected := 193050
	if got != expected {
		t.Errorf("\ngot: %d\nexp: %d", got, expected)
	}
}
