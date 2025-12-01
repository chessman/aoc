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

func simulate(m [][]rune) {
	for i := 1; i < len(m); i++ {
		for j := 0; j < len(m[i]); j++ {
			if m[i-1][j] == '|' || m[i-1][j] == 'S' {
				if m[i][j] == '^' {
					if j-1 >= 0 {
						m[i][j-1] = '|'
					}
					if j+1 < len(m[i]) {
						m[i][j+1] = '|'
					}
				} else {
					m[i][j] = '|'
				}
			}
		}
	}
}

func printMap(m [][]rune) {
	for i := range m {
		for j := 0; j < len(m[i]); j++ {
			fmt.Printf("%c", m[i][j])
		}
		fmt.Println()
	}
}

func totalSplits(m [][]rune) int {
	count := 0
	for i := 2; i < len(m); i++ {
		for j := 0; j < len(m[i]); j++ {
			if m[i][j] == '^' && m[i-1][j] == '|' {
				count++
			}
		}
	}
	return count
}

type C struct {
	i, j int
}

var cache = make(map[C]int)

func totalPaths(m [][]rune, starti, startj int) (res int) {
	if val, ok := cache[C{starti, startj}]; ok {
		return val
	}

	defer func() {
		cache[C{starti, startj}] = res
	}()

	if starti >= len(m) {
		return 1
	}

	if m[starti][startj] == '^' {
		return totalPaths(m, starti+1, startj-1) + totalPaths(m, starti+1, startj+1)
	}

	return totalPaths(m, starti+1, startj)
}

func findStart(m [][]rune) (int, int) {
	for j := 0; j < len(m[0]); j++ {
		if m[0][j] == 'S' {
			return 1, j
		}
	}
	return -1, -1
}

func main() {
	m, err := parse("data/p07-input.txt")
	if err != nil {
		panic(err)
	}

	simulate(m)
	//printMap(m)

	fmt.Println("Part 1: ", totalSplits(m))
	starti, startj := findStart(m)
	fmt.Println("Part 2: ", totalPaths(m, starti, startj))
}
