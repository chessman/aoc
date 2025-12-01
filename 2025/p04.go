//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
)

func parse(filename string) ([][]rune, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var m [][]rune

	for scanner.Scan() {
		line := scanner.Text()
		var row []rune
		for _, char := range line {
			row = append(row, char)
		}
		m = append(m, row)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return m, nil
}

func adjCount(m [][]rune, i, j int) int {
	count := 0
	directions := [][2]int{
		{-1, 0},
		{1, 0},
		{0, -1},
		{0, 1},
		{-1, -1},
		{-1, 1},
		{1, -1},
		{1, 1},
	}

	for _, dir := range directions {
		ni, nj := i+dir[0], j+dir[1]
		if ni >= 0 && ni < len(m) && nj >= 0 && nj < len(m[ni]) {
			if m[ni][nj] == '@' {
				count++
			}
		}
	}

	return count
}

func forkliftRemove(m [][]rune) int {
	count := 0
	for i := range m {
		for j := 0; j < len(m[i]); j++ {
			if m[i][j] == '@' {
				if adjCount(m, i, j) < 4 {
					m[i][j] = '.'
					count++
				}
			}
		}
	}
	return count
}

func totalRolls(m [][]rune) int {
	total := 0
	for i := range m {
		for j := 0; j < len(m[i]); j++ {
			if m[i][j] == '@' {
				total++
			}
		}
	}
	return total
}

func main() {
	m, err := parse("data/p04-input.txt")
	if err != nil {
		panic(err)
	}

	initial := totalRolls(m)
	fmt.Println("Part 1: ", forkliftRemove(m))

	for forkliftRemove(m) > 0 {
	}

	fmt.Println("Part 2: ", initial-totalRolls(m))
}
