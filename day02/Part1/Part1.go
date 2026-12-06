package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func readFile(input io.Reader) (string, error) {
	scanner := bufio.NewScanner(input)

	var line string
	for scanner.Scan() {
		line = scanner.Text()
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return "", err
	}

	return line, nil
}

var pattern = map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}

type Position struct {
	traveled int
	waypoint int
}

func calculateDifference(curr *Position, nextWaypoint int) {
	switch {
	case nextWaypoint > curr.waypoint:
		curr.traveled += nextWaypoint - curr.waypoint
		curr.waypoint = nextWaypoint
	case nextWaypoint < curr.waypoint:
		curr.traveled += 6 - curr.waypoint + nextWaypoint
		curr.waypoint = nextWaypoint
	default:
		// Same letter i.e. r == curr and r == next
		curr.traveled += 6
	}
}

func travel(curr *Position, next rune) {
	nextWaypoint := pattern[next]
	calculateDifference(curr, nextWaypoint)
}

func solve(r io.Reader) (int, error) {
	programme, err := readFile(r)
	if err != nil {
		return 0, err
	}

	var curr = Position{
		traveled: 0,
		waypoint: 1,
	}
	for _, letter := range programme {
		// prev := curr.traveled
		// fmt.Printf("curr total: %d, current waypoint: %d, next waypoint: %c", prev, curr.waypoint, letter)
		travel(&curr, letter)
		// fmt.Printf(", added: %d\n", curr.traveled-prev)
	}

	fmt.Println("overall distance: ", curr.traveled)
	return curr.traveled, nil
}

func main() {
	fileName := "input/example.txt"
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("opening %s: %v", fileName, err)
	}
	defer f.Close()
	solve(f)
}
