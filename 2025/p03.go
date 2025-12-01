//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func parse(filename string) ([][]int, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var batteries [][]int
	for {
		if !scanner.Scan() {
			return batteries, nil
		}
		var bats []int
		line := scanner.Text()
		for _, ch := range line {
			val, err := strconv.Atoi(string(ch))
			if err != nil {
				return nil, err
			}
			bats = append(bats, val)
		}
		batteries = append(batteries, bats)
	}
}

func maxIndex(line []int) int {
	maxIdx := 0
	maxVal := line[0]
	for i := 1; i < len(line); i++ {
		if maxVal < line[i] {
			maxIdx = i
			maxVal = line[i]
		}
	}
	return maxIdx
}

func maxJoltage(line []int, n int) []int {
	if n == 0 {
		return []int{}
	}

	if n == len(line) {
		return line
	}

	maxIdx := maxIndex(line[:len(line)-n+1])
	return append([]int{line[maxIdx]}, maxJoltage(line[maxIdx+1:], n-1)...)
}

func joltage2int(joltage []int) int {
	var s string
	for i := range joltage {
		s += strconv.Itoa(joltage[i])
	}
	res, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return res
}

func maxJoltageSum(batteries [][]int, n int) int {
	sum := 0
	for i := range batteries {
		sum += joltage2int(maxJoltage(batteries[i], n))
	}
	return sum
}

func main() {
	batteries, err := parse("data/p03.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Part 1:", maxJoltageSum(batteries, 2))
	fmt.Println("Part 2:", maxJoltageSum(batteries, 12))
}
