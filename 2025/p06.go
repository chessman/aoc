//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseRaw(filename string) ([]string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var m []string

	for scanner.Scan() {
		m = append(m, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return m, nil
}

func parse(filename string) ([][]string, error) {
	lines, err := parseRaw(filename)
	if err != nil {
		return nil, err
	}

	opLine := lines[len(lines)-1]

	var lens []int
	for len(opLine) > 0 {
		cur := 1
		for cur < len(opLine) && opLine[cur] == ' ' {
			cur++
		}
		lens = append(lens, cur)
		opLine = opLine[cur:]
	}

	var m [][]string

	for _, line := range lines {
		var newLine []string
		for _, l := range lens {
			newLine = append(newLine, line[0:l])
			line = line[l:]
		}
		m = append(m, newLine)
	}

	return m, nil
}

func atoi(s string) int {
	val, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return val
}

func part1Apply(vals []string, op string) int {
	switch strings.TrimSpace(op) {
	case "+":
		sum := 0
		for _, v := range vals {
			sum += atoi(v)
		}
		return sum
	case "*":
		prod := 1
		for _, v := range vals {
			prod *= atoi(v)
		}
		return prod
	}
	return 0
}

func part2Apply(vals []string, op string) int {
	var colVals []string
	for l := len(vals[0]) - 1; l >= 0; l-- {
		var colVal []rune
		for _, v := range vals {
			if v[l] != ' ' {
				colVal = append(colVal, rune(v[l]))
			}
		}
		if len(colVal) > 0 {
			colVals = append(colVals, string(colVal))
		}
	}
	return part1Apply(colVals, op)
}

func grandTotal(m [][]string, applyOp func([]string, string) int) int {
	sum := 0
	for x := range m[0] {
		op := m[len(m)-1][x]
		var vals []string
		for y := 0; y < len(m)-1; y++ {
			vals = append(vals, m[y][x])
		}
		sum += applyOp(vals, op)
	}
	return sum
}

func main() {
	m, err := parse("data/p06-input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1: ", grandTotal(m, part1Apply))
	fmt.Println("Part 2: ", grandTotal(m, part2Apply))
}
