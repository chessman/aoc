//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func atoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return val
}

type Region struct {
	W  int
	H  int
	Ps []int
}

func parse(filename string) ([]Region, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var regions []Region
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 3 || line[2] != 'x' {
			continue
		}

		var region Region
		split := strings.Split(line, ": ")

		presents := strings.Split(split[1], " ")
		var ps []int
		for _, p := range presents {
			ps = append(ps, atoi(p))
		}

		region = Region{
			W:  atoi(strings.TrimSpace(split[0][:2])),
			H:  atoi(strings.TrimSpace(split[0][3:])),
			Ps: ps,
		}

		regions = append(regions, region)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return regions, nil
}

func part1(regions []Region) int {
	total := 0
	for _, r := range regions {
		sum := 0
		for _, p := range r.Ps {
			sum += p * 9
		}
		if r.W*r.H >= sum {
			total++
		}
	}
	return total
}

func main() {
	rs, err := parse("data/p12-input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	//fmt.Println("Parsed regions:", rs)

	fmt.Println("Part 1:", part1(rs))
}
