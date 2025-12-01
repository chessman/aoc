//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Range struct {
	From int
	To   int
}

func parse(filename string) ([]Range, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	scanner.Scan()
	line := scanner.Text()

	rangeStrs := strings.Split(line, ",")

	var ranges []Range
	for _, rs := range rangeStrs {
		bounds := strings.Split(rs, "-")
		from, err := strconv.Atoi(bounds[0])
		if err != nil {
			panic(err)
		}
		to, err := strconv.Atoi(bounds[1])
		if err != nil {
			panic(err)
		}
		ranges = append(ranges, Range{From: from, To: to})
	}

	return ranges, nil
}

func part1InvalidIDs(ranges []Range) []int {
	var ids []int
	for _, r := range ranges {
		ids = append(ids, part1InvalidIDsInRange(r)...)
	}
	return ids
}

func sum(slice []int) int {
	sum := 0
	for _, v := range slice {
		sum += v
	}
	return sum
}

func part1InvalidIDsInRange(r Range) []int {
	var ids []int
	from := strconv.Itoa(r.From)
	halfFromStr := from[:len(from)/2]
	halfFrom, _ := strconv.Atoi(halfFromStr)
	for {
		check, _ := strconv.Atoi(strconv.Itoa(halfFrom) + strconv.Itoa(halfFrom))
		if check > r.To {
			return ids
		}

		if check >= r.From {
			ids = append(ids, check)
		}

		halfFrom++
	}
}

func fill(s string, length int) string {
	if len(s) >= length {
		return ""
	}

	if length%len(s) != 0 {
		return ""
	}

	return strings.Repeat(s, length/len(s))
}

func numlen(n int) int {
	return len(strconv.Itoa(n))
}

func intPow(n, m int) int {
	if m == 0 {
		return 1
	}

	if m == 1 {
		return n
	}

	result := n
	for i := 2; i <= m; i++ {
		result *= n
	}
	return result
}

func part2InvalidIDsInRange(r Range) map[int]bool {
	idmap := make(map[int]bool)
	from := strconv.Itoa(r.From)
	to := strconv.Itoa(r.To)
	for prefix := 1; prefix < intPow(10, len(to)/2); prefix++ {
		for length := len(from); length <= len(to); length++ {
			check, _ := strconv.Atoi(fill(strconv.Itoa(prefix), length))
			if check >= r.From && check <= r.To {
				idmap[check] = true
			}
		}
	}

	return idmap
}

func part2InvalidIDs(ranges []Range) []int {
	idmap := make(map[int]bool)
	for _, r := range ranges {
		for id := range part2InvalidIDsInRange(r) {
			idmap[id] = true
		}
	}

	return slices.Collect(maps.Keys(idmap))
}

func main() {
	ranges, err := parse("data/p02-input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Part 1:", sum(part1InvalidIDs(ranges)))
	fmt.Println("Part 2:", sum(part2InvalidIDs(ranges)))

	// 31680314021 is too high
}
