package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func openFile(fileName string) (*os.File, error) {
	input, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}

	return input, nil
}

func createMap(input *os.File) map[int]int {
	scanner := bufio.NewScanner(input)
	counts := make(map[int]int)

	for scanner.Scan() {
		line, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error hit when reading file, ", err)
			return nil
		}
		counts[line]++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
		return counts
	}
	return counts
}

type Count struct {
	Number    int
	Frequency int
}

func findTop3(counts map[int]int) (int, int, int) {
	var p1, p2, p3 Count
	for k, v := range counts {
		switch {
		case v > p1.Frequency:
			p3.Number, p3.Frequency = p2.Number, p2.Frequency
			p2.Number, p2.Frequency = p1.Number, p1.Frequency
			p1.Number, p1.Frequency = k, v
		case v > p2.Frequency:
			p3.Number, p3.Frequency = p2.Number, p2.Frequency
			p2.Number, p2.Frequency = k, v
		case v > p3.Frequency:
			p3.Number, p3.Frequency = k, v
		default:
		}
	}

	return p1.Number, p2.Number, p3.Number
}

func solve(fileName string) (int, error) {
	input, err := openFile(fileName)
	if err != nil {
		return 0, err
	}
	defer input.Close()

	counts := createMap(input)

	first, second, third := findTop3(counts)

	res := first * second * third
	fmt.Println("res: ", res)
	return res, nil
}

func main() {
	solve("input/example.txt")
}
