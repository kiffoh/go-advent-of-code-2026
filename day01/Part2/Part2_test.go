package main

import (
	"testing"
)

func TestSolve(t *testing.T) {
	t.Run("example", func(t *testing.T) {
		got, _ := solve("../input/example.txt")
		want := 193050
		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
	t.Run("input", func(t *testing.T) {
		got, _ := solve("../input/input.txt")
		want := 388672872
		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}
