//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Rotation struct {
	Direction string
	Steps     int
}

func parse(filename string) ([]Rotation, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var rotations []Rotation
	for {
		if !scanner.Scan() {
			return rotations, nil
		}
		line := scanner.Text()

		var r Rotation
		r.Direction = string(line[0])
		r.Steps, err = strconv.Atoi(line[1:])
		rotations = append(rotations, r)
	}
}

func numberOfZeros(start int, rotations []Rotation) int {
	state := start
	zeros := 0
	for _, r := range rotations {
		if r.Direction == "R" {
			state += r.Steps
		} else {
			state -= r.Steps
		}
		if state < 0 || state > 99 {
			state %= 100
		}
		if state < 0 {
			state += 100
		}
		if state == 0 {
			zeros++
		}
	}
	return zeros
}

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

func numberOfPassingZero(start int, rotations []Rotation) int {
	state := start
	zeros := 0
	for _, r := range rotations {
		var newState int
		if r.Direction == "R" {
			newState = state + r.Steps
		} else {
			newState = state - r.Steps
		}
		if abs(newState) >= 100 {
			zeros += abs(newState) / 100
		} else if newState == 0 {
			zeros++
		}

		if newState < 0 && state > 0 {
			zeros++
		}

		newState %= 100

		if newState < 0 {
			newState += 100
		}

		state = newState
	}

	return zeros
}

func main() {
	rotations, err := parse("data/p01.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Part 1:", numberOfZeros(50, rotations))
	fmt.Println("Part 2:", numberOfPassingZero(50, rotations))
}
