//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Machine struct {
	Indicators []bool
	Buttons    [][]int
	Joltage    []int
}

func atoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return val
}

// Parses this:
// [.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
// [...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}
func parse(filename string) ([]Machine, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	var res []Machine
	for scanner.Scan() {
		line := scanner.Text()
		re := regexp.MustCompile(`^\s*(\[[^\]]*\])\s*((?:\([^)]*\)\s*)+)\s*(\{[^}]*\})\s*$`)
		matches := re.FindStringSubmatch(line)
		var m Machine
		for _, c := range matches[1][1 : len(matches[1])-1] {
			m.Indicators = append(m.Indicators, c == '#')
		}

		for btns := range strings.SplitSeq(matches[2], ")") {
			btns = strings.TrimSpace(btns)
			if btns == "" {
				continue
			}
			btns = strings.TrimPrefix(btns, "(")
			var btnList []int
			for b := range strings.SplitSeq(btns, ",") {
				btnList = append(btnList, atoi(b))
			}
			m.Buttons = append(m.Buttons, btnList)
		}

		joltageStr := strings.TrimSpace(matches[3])
		joltageStr = strings.TrimPrefix(joltageStr, "{")
		joltageStr = strings.TrimSuffix(joltageStr, "}")
		for j := range strings.SplitSeq(joltageStr, ",") {
			m.Joltage = append(m.Joltage, atoi(strings.TrimSpace(j)))
		}

		res = append(res, m)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func applyButtons(m Machine, btns [][]int) bool {
	indicators := make([]bool, len(m.Indicators))
	for _, btn := range btns {
		for _, ind := range btn {
			indicators[ind] = !indicators[ind]
		}
	}

	return slices.Equal(m.Indicators, indicators)
}

func combinations[T any](a []T, k int) [][]T {
	var res [][]T
	if k <= 0 || k > len(a) {
		return res
	}

	comb := make([]T, k)

	var dfs func(start, idx int)
	dfs = func(start, idx int) {
		if idx == k {
			tmp := make([]T, k)
			copy(tmp, comb)
			res = append(res, tmp)
			return
		}

		for i := start; i < len(a)-(k-idx)+1; i++ {
			comb[idx] = a[i]
			dfs(i+1, idx+1)
		}
	}

	dfs(0, 0)
	return res
}

func minPresses(m Machine) int {
	if slices.Equal(m.Indicators, make([]bool, len(m.Indicators))) {
		return 0
	}

	for i := 1; i <= len(m.Buttons); i++ {
		combos := combinations(m.Buttons, i)
		for _, combo := range combos {
			if applyButtons(m, combo) {
				return i
			}
		}
	}

	panic("No solution found")
}

type cache map[string]int

func cacheKey(m Machine) string {
	return fmt.Sprintf("%v|%v", m.Buttons, m.Joltage)
}

func applyJoltage(m Machine, buttonIdx int, times int) (Machine, bool) {
	newJoltage := slices.Clone(m.Joltage)
	for _, idx := range m.Buttons[buttonIdx] {
		newJoltage[idx] -= times
		if newJoltage[idx] < 0 {
			return Machine{}, false
		}
	}
	return Machine{Joltage: newJoltage, Buttons: slices.Delete(slices.Clone(m.Buttons), buttonIdx, buttonIdx+1)}, true
}

// func trySolve(m Machine) int {
// 	newJoltage := slices.Clone(m.Joltage)
// 	idx := m.Buttons[0][0]
// 	n := newJoltage[idx]
// 	for _, idx := range m.Buttons[0] {
// 		newJoltage[idx] -= n
// 	}
// 	for i := range newJoltage {
// 		if newJoltage[i] != 0 {
// 			return -1
// 		}
// 	}
// 	return n
// }

func noSolution(m Machine) bool {
	indices := make([]int, len(m.Joltage))
	for _, btn := range m.Buttons {
		for _, bt := range btn {
			indices[bt]++
		}
	}

	for i, idx := range indices {
		if idx == 0 && m.Joltage[i] != 0 {
			return true
		}
	}

	return false
}

func pickButton(m Machine) int {
	indices := make([]int, len(m.Joltage))
	for _, btn := range m.Buttons {
		for _, bt := range btn {
			indices[bt]++
		}
	}

	minpositive := math.MaxInt
	for _, idx := range indices {
		if idx != 0 && idx < minpositive {
			minpositive = idx
		}
	}

	idx := slices.Index(indices, minpositive)
	return slices.IndexFunc(m.Buttons, func(btn []int) bool {
		return slices.Contains(btn, idx)
	})
}

func minJoltageOptimizer(m Machine, c cache) int {
	// if res, ok := c[cacheKey(m)]; ok {
	// 	return res
	// }

	for i := range m.Joltage {
		if m.Joltage[i] != 0 {
			break
		}
		if i == len(m.Joltage)-1 {
			return 0
		}
	}

	if noSolution(m) {
		return math.MaxInt / 2
	}

	if len(m.Buttons) == 0 {
		return math.MaxInt / 2
	}

	minval := math.MaxInt / 2

	buttonIdx := pickButton(m)
	//fmt.Println("Picking button", buttonIdx, "for", m)
	for times := 0; ; times++ {
		newM, ok := applyJoltage(m, buttonIdx, times)
		if !ok {
			break
		}

		val := minJoltageOptimizer(newM, c)

		if val+times < minval {
			minval = val + times
		}
	}

	//fmt.Println("Caching for", cacheKey(m), "value", minval)
	//c[cacheKey(m)] = minval
	return minval
}

func minJoltageSum(ms []Machine) int {
	sum := 0
	for _, m := range ms {
		fmt.Println("Processing machine with joltage", m.Joltage)
		res := minJoltageOptimizer(m, make(cache))
		fmt.Println("Result:", res)
		sum += res
	}
	return sum
}

func minPressesSum(machines []Machine) int {
	sum := 0
	for _, m := range machines {
		sum += minPresses(m)
	}
	return sum
}

func main() {
	ms, err := parse("data/p10-input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	//fmt.Println(ms)
	//fmt.Println(applyButtons(ms[1], [][]int{{0, 4}, {0, 1, 2}, {1, 2, 3, 4}}))

	fmt.Println("Part 1:", minPressesSum(ms))
	// 129351348 is too low
	// 129411462 is too low
	// 4634026886 is too high
	// 1396463530 is not the right answer
	// 2036560152 is not the right answer
	// 4548829490 is not the right answer
	fmt.Println("Part 2:", minJoltageSum(ms))
}
