//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type C struct {
	X int
	Y int
}

func atoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return val
}

func parse(filename string) ([]C, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var res []C
	for scanner.Scan() {
		line := scanner.Text()
		split := strings.Split(line, ",")
		res = append(res, C{atoi(split[0]), atoi(split[1])})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func maxRectangle(cs []C) int {
	area := 0
	for _, c1 := range cs {
		for _, c2 := range cs {
			w := abs(c2.X - c1.X + 1)
			h := abs(c2.Y - c1.Y + 1)
			a := w * h

			if a > area {
				area = a
			}
		}
	}
	return area
}

// func createGrid(cs []C) [][]rune {
// 	maxX, maxY := 0, 0
// 	for _, c := range cs {
// 		if c.X > maxX {
// 			maxX = c.X
// 		}
// 		if c.Y > maxY {
// 			maxY = c.Y
// 		}
// 	}

// 	var m [][]rune
// 	var row []rune
// 	for x := 0; x <= maxX; x++ {
// 		row = append(row, '.')
// 	}
// 	for y := 0; y <= maxY; y++ {
// 		m = append(m, row)
// 	}

// 	for _, c := range cs {
// 		m[c.Y][c.X] = '#'
// 	}

// 	return m
// }

type Range struct {
	A int
	B int
}

func NewRange(a, b int) Range {
	if a < b {
		return Range{a, b}
	}
	return Range{b, a}
}

func (r Range) PartiallyOverlaps(r2 Range) bool {
	// First, must overlap at all
	overlaps := r.A <= r2.B && r2.A <= r.B
	return overlaps && !r.Includes(r2) && !r2.Includes(r)
}

func (r Range) ContainsPointInside(p int) bool {
	return r.A < p && p < r.B
}

func (r Range) ContainsPoint(p int) bool {
	return r.A <= p && p <= r.B
}

func (r Range) Includes(r2 Range) bool {
	return r.A <= r2.A && r.B >= r2.B
}

func (r Range) Intersects(r2 Range) bool {
	return r.A <= r2.B && r2.A <= r.B
}

func (r Range) Contains(r2 Range) bool {
	return r.A <= r2.A && r.B >= r2.B
}

func (r Range) NotIntersects(r2 Range) bool {
	return r.B < r2.A || r2.B < r.A
}

func checkCandidate(cs []C, c1, c2 C) bool {
	newCs := append(cs, cs[0])
	xRange := NewRange(c1.X, c2.X)
	yRange := NewRange(c1.Y, c2.Y)
	for i := 0; i < len(newCs)-1; i++ {
		if newCs[i].X == newCs[i+1].X {
			edgeY := NewRange(newCs[i].Y, newCs[i+1].Y)
			if xRange.ContainsPointInside(newCs[i].X) {
				if yRange.Intersects(edgeY) {
					return false
				}
			}
		} else {
			edgeX := NewRange(newCs[i].X, newCs[i+1].X)
			if yRange.ContainsPointInside(newCs[i].Y) {
				if xRange.Intersects(edgeX) {
					return false
				}
			}
		}
	}

	return true
}

func part2MaxRectangle(cs []C) int {
	area := 0
	for _, c1 := range cs {
		for _, c2 := range cs {
			w := abs(c2.X - c1.X + 1)
			h := abs(c2.Y - c1.Y + 1)
			a := w * h

			if a > area {
				if checkCandidate(cs, c1, c2) {
					area = a
				}
			}
		}
	}
	return area
}

func main() {
	cs, err := parse("data/p09.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Part 1:", maxRectangle(cs))
	// 129351348 is too low
	// 129411462 is too low
	// 4634026886 is too high
	// 1396463530 is not the right answer
	// 2036560152 is not the right answer
	// 4548829490 is not the right answer
	fmt.Println("Part 2:", part2MaxRectangle(cs))
}
