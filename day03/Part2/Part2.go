package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

var arr [][]rune
var maxX, maxY int

func readFile(input io.Reader) error {
	scanner := bufio.NewScanner(input)

	var res [][]rune
	for scanner.Scan() {
		line := scanner.Text()
		res = append(res, []rune(line))
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return err
	}

	arr = res
	maxY = len(res)
	maxX = len(res[0])

	return nil
}

type Coordinate struct {
	x int
	y int
}

func isSquare(p1, p2 Coordinate) int {
	count := 0
	for i := original.y + 1; i < maxY; i++ {
		if arr[i][original.x] == '#' {
			diff := i - original.y
			if original.x+diff < maxX {
				// fmt.Printf("original %v, new #: %d, diff: %v\n", original, i, diff)
				top_right := arr[original.y][original.x+diff] == '#'
				bottom_right := arr[i][original.x+diff] == '#'
				// top left is: original; bottom left is: (i, original.x)
				square := top_right && bottom_right
				if square {
					count++
				}
			}
		}
	}
	return count
}

func isSquare(outer, inner Coordinate) int {
	diffX := (outer.x - inner.x)
	diffY := inner.y - outer.y

	

	if original.x+diff < maxX {
		// fmt.Printf("original %v, new #: %d, diff: %v\n", original, i, diff)
		top_right := arr[original.y][original.x+diff] == '#'
		bottom_right := arr[i][original.x+diff] == '#'
		// top left is: original; bottom left is: (i, original.x)
		square := top_right && bottom_right
		if square {
			count++
		}
	}
}

func getHashtags() []Coordinate {
	var hashtags []Coordinate
	for y := 0; y < maxY-1; y++ {
		for x := 0; x < maxX-1; x++ {
			if arr[y][x] == '#' {
				hashtags = append(hashtags, Coordinate{y: y, x: x})
			}
		}
	}
	return hashtags
}

func solve(input io.Reader) (int, error) {
	err := readFile(input)
	if err != nil {
		return 0, err
	}
	hashtags := getHashtags()

	total := 0
	for i, outer := range hashtags {
		for j := i + 1; j < len(hashtags); j++ {
			inner := hashtags[j]
			total += findAllSquares(outer, inner)
		}
	}
	return total, nil
}

func main() {
	fileName := "input/example.txt"
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("opening %s: %v", fileName, err)
	}
	defer f.Close()
	total, err := solve(f)
	fmt.Println("total: ", total)
}
