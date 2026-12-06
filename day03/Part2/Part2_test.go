package main

import (
	"io"
	"strings"
	"testing"
)

func TestSolve(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "example_1", input: `#...#
.....
.....
.....
#...#`, want: 1},
		{name: "example_1", input: `.#..#
.....
.....
.#..#
.....
`, want: 1},
		{name: "example_1", input: `.....
.....
.##..
.##..
.....`, want: 1},
		{name: "example_1", input: `#.###
.##.#
##.##
.#.#.
.##.#
`, want: 1},
		{name: "example_2", input: `#..#
.##.
.##.
#..#`, want: 2},
		{name: "example_2", input: `#...#
.....
..#.#
.....
#.#.#`, want: 2},
		{name: "example_2", input: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, want: 2},
		{name: "example_2", input: `.##..
.##.#
.....
#.##.
..##.`, want: 2},
		{name: "example_5", input: `#.#.#
.....
#.#.#
.....
#.#.#`, want: 5},
		{name: "example_30", input: `#####
#####
#####
#####
#####`, want: 30},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var r io.Reader = strings.NewReader(tc.input)

			got, err := solve(r)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}

	// t.Run("input", func(t *testing.T) {
	// 	fileName := "../input/input.txt"
	// 	f, err := os.Open(fileName)
	// 	if err != nil {
	// 		t.Fatalf("opening %s: %v", fileName, err)
	// 	}
	// 	defer f.Close()

	// 	got, err := solve(f)
	// 	want := 3384
	// 	if err != nil {
	// 		t.Fatalf("unexpected error: %v", err)
	// 	}
	// 	if got != want {
	// 		t.Errorf("got %d, want %d", got, want)
	// 	}
	// })
}
