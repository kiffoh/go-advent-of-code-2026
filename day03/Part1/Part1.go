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

func findAllSquares(original Coordinate) int {
	count := 0
	for i := original.y + 1; i < maxY; i++ {
		if arr[i][original.x] == '#' {
			diff := i - original.y
			if original.x+diff < maxX {
				// fmt.Printf("original %v, new #: %d, diff: %v\n", original, i, diff)
				topRight := arr[original.y][original.x+diff] == '#'
				bottomRight := arr[i][original.x+diff] == '#'
				// top left is: original; bottom left is: (i, original.x)
				square := topRight && bottomRight
				if square {
					count++
				}
			}
		}
	}
	return count
}

func solve(input io.Reader) (int, error) {
	err := readFile(input)
	if err != nil {
		return 0, err
	}
	total := 0
	for y := 0; y < maxY-1; y++ {
		for x := 0; x < maxX-1; x++ {
			// fmt.Printf("(%d, %d)\n", y, x)
			if arr[y][x] == '#' {
				total += findAllSquares(Coordinate{y: y, x: x})
			}
		}
	}
	return total, nil
}

func main() {
	fileName := "input/input.txt"
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("opening %s: %v", fileName, err)
	}
	defer f.Close()
	total, err := solve(f)
	fmt.Println("total: ", total)
}
