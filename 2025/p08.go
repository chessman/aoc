//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type C struct {
	X int
	Y int
	Z int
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

	var cs []C

	for scanner.Scan() {
		line := scanner.Text()
		coords := strings.Split(line, ",")
		cs = append(cs, C{atoi(coords[0]), atoi(coords[1]), atoi(coords[2])})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return cs, nil
}

func distance(a, b C) float64 {
	dx := float64(a.X - b.X)
	if dx < 0 {
		dx = -dx
	}
	dy := float64(a.Y - b.Y)
	if dy < 0 {
		dy = -dy
	}
	dz := float64(a.Z - b.Z)
	if dz < 0 {
		dz = -dz
	}
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

type Dist struct {
	From C
	To   C
	dist float64
}

func calcdists(cs []C) []Dist {
	var dists []Dist
	for i := 0; i < len(cs); i++ {
		for j := i + 1; j < len(cs); j++ {
			dists = append(dists, Dist{From: cs[i], To: cs[j], dist: distance(cs[i], cs[j])})
		}
	}

	slices.SortFunc(dists, func(a, b Dist) int {
		if a.dist < b.dist {
			return -1
		}
		if a.dist > b.dist {
			return 1
		}
		return 0
	})

	return dists
}

func initCircuits(cs []C) map[C]*[]C {
	circuits := make(map[C]*[]C)
	for i := 0; i < len(cs); i++ {
		circuits[cs[i]] = &[]C{cs[i]}
	}
	return circuits
}

func connectN(circuits map[C]*[]C, cs []C, dists []Dist, n int) map[C]*[]C {
	for _, dist := range dists[:n] {
		circuitFrom := circuits[dist.From]
		circuitTo := circuits[dist.To]
		if circuitFrom == circuitTo {
			continue
		}
		*circuitFrom = append(*circuitFrom, *circuitTo...)
		for _, member := range *circuitTo {
			circuits[member] = circuitFrom
		}
	}

	return circuits
}

func sizeOfTopN(circuits map[C]*[]C, n int) []int {
	vals := slices.Collect(maps.Values(circuits))

	var unique [][]C
	m := make(map[*[]C]bool)
	for _, v := range vals {
		if !m[v] {
			unique = append(unique, *v)
			m[v] = true
		}
	}

	slices.SortFunc(unique, func(a, b []C) int {
		if len(a) < len(b) {
			return 1
		}
		if len(a) > len(b) {
			return -1
		}
		return 0
	})

	var res []int
	for i := range n {
		res = append(res, len(unique[i]))
	}

	return res
}

func mult(a []int) int {
	prod := 1
	for _, v := range a {
		prod *= v
	}
	return prod
}

func allConnected(circuits map[C]*[]C) bool {
	vals := slices.Collect(maps.Values(circuits))

	var unique [][]C
	m := make(map[*[]C]bool)
	for _, v := range vals {
		if !m[v] {
			unique = append(unique, *v)
			m[v] = true
		}
	}

	return len(unique) == 1
}

func main() {
	cs, err := parse("data/p08-input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	dists := calcdists(cs)
	nConnect := 1000
	if len(dists) < nConnect {
		nConnect = 10
	}

	circuits := initCircuits(cs)
	circuits = connectN(circuits, cs, dists, nConnect)
	sizes := sizeOfTopN(circuits, 3)

	fmt.Println("Sizes of top 3 circuits:", sizes)

	for allConnected(circuits) == false {
		nConnect++
		circuits = connectN(circuits, cs, dists, nConnect)
	}

	fmt.Println("Part 1:", mult(sizes))
	fmt.Println("Part 2:", dists[nConnect-1].From.X*dists[nConnect-1].To.X)
}
