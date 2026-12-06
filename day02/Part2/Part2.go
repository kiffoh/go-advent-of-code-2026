package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func createMap(input io.Reader) (map[rune]int, int, error) {
	scanner := bufio.NewScanner(input)
	counts := make(map[rune]int)

	var lineLength int
	for scanner.Scan() {
		line := scanner.Text()
		lineLength = len(line)
		for _, letter := range line {
			counts[letter]++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return counts, 0, err
	}
	return counts, lineLength, nil
}

var pattern = map[int]rune{1: 'r', 2: 'o', 3: 'y', 4: 'g', 5: 'b', 6: 'v'}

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

func travel(curr *Position, counts map[rune]int) {
	nextWaypoint := curr.waypoint
	for i := 0; i < 6; i++ {
		if counts[pattern[nextWaypoint]] > 0 {
			// fmt.Printf(", furthest waypoint: %c", pattern[nextWaypoint])
			calculateDifference(curr, nextWaypoint)
			counts[pattern[nextWaypoint]]--
			return
		}

		if nextWaypoint == 1 {
			nextWaypoint = 6
		} else {
			nextWaypoint--
		}
	}
}

func findRearrangedDistance(input io.Reader, curr *Position) {
	counts, iterations, err := createMap(input)
	if err != nil {
		fmt.Printf("Error: %v", err)
		return
	}

	for ; iterations > 0; iterations-- {
		// prev := curr.traveled
		// fmt.Printf("curr total: %d, current waypoint: %c", prev, pattern[curr.waypoint])
		travel(curr, counts)
		// fmt.Printf(", added: %d\n", curr.traveled-prev)
	}
}

func solve(r io.Reader) (int, error) {
	var curr = Position{
		traveled: 0,
		waypoint: 1,
	}
	findRearrangedDistance(r, &curr)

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
