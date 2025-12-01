//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Range struct {
	From int
	To   int
}

func atoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return val
}

func parse(filename string) ([]Range, []int, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var ranges []Range
	for {
		if !scanner.Scan() {
			panic("unexpected EOF while reading ranges")
		}
		line := scanner.Text()
		if line == "" {
			break
		}

		sp := strings.Split(line, "-")
		ranges = append(ranges, Range{From: atoi(sp[0]), To: atoi(sp[1])})
	}

	var ingridients []int
	for {
		if !scanner.Scan() {
			return ranges, ingridients, nil
		}

		ingridients = append(ingridients, atoi(scanner.Text()))
	}
}

func howManyFresh(ranges []Range, ingridients []int) int {
	fresh := 0
NEXT:
	for _, ing := range ingridients {
		for _, r := range ranges {
			if ing >= r.From && ing <= r.To {
				fresh++
				continue NEXT
			}
		}
	}
	return fresh
}

func allFresh(ranges []Range) int {
	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].From < ranges[j].From
	})

	var merged []Range
	i := 0
	for i < len(ranges) {
		from := ranges[i].From
		to := ranges[i].To
		for {
			i++
			if i < len(ranges) && ranges[i].From <= to {
				if ranges[i].To >= to {
					to = ranges[i].To
				}
			} else {
				merged = append(merged, Range{From: from, To: to})
				break
			}
		}
	}

	fmt.Println("Merged ranges:", merged)

	total := 0
	for _, r := range merged {
		total += r.To - r.From + 1
	}

	return total
}

func main() {
	ranges, ingridients, err := parse("data/p05-input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Part 1:", howManyFresh(ranges, ingridients))
	fmt.Println("Part 2:", allFresh(ranges))
}
