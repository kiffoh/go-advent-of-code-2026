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

func MaxCount() Count {
	return Count{
		Number:    0,
		Frequency: int(^uint(0) >> 1),
	}
}

func findBottom3(counts map[int]int) (int, int, int) {
	p1, p2, p3 := MaxCount(), MaxCount(), MaxCount()
	for k, v := range counts {
		switch {
		case v < p1.Frequency:
			p3.Number, p3.Frequency = p2.Number, p2.Frequency
			p2.Number, p2.Frequency = p1.Number, p1.Frequency
			p1.Number, p1.Frequency = k, v
		case v < p2.Frequency:
			p3.Number, p3.Frequency = p2.Number, p2.Frequency
			p2.Number, p2.Frequency = k, v
		case v < p3.Frequency:
			p3.Number, p3.Frequency = k, v
		default:
		}
	}

	return p1.Number, p2.Number, p3.Number
}

func solve(fileName string) (int, error) {
	input, error := openFile(fileName)
	if error != nil {
		return 0, error
	}
	defer input.Close()

	counts := createMap(input)

	first, second, third := findBottom3(counts)

	res := first * second * third
	fmt.Println("res: ", res)

	return res, nil
}

func main() {
	solve("input/example.txt")
}
