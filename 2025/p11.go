//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func parse(filename string) (map[string][]string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)

	res := make(map[string][]string)
	for scanner.Scan() {
		line := scanner.Text()
		key, others := line[:3], line[5:]
		split := strings.Split(others, " ")
		res[key] = split
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

var cache map[string]int = make(map[string]int)

func numberOfPaths(devices map[string][]string, from string, to string) int {
	if from == to {
		return 1
	}

	totalPaths := 0
	for _, neighbor := range devices[from] {
		if res, ok := cache[fmt.Sprintf("%s-%s", neighbor, to)]; ok {
			totalPaths += res
			continue
		}

		res := numberOfPaths(devices, neighbor, to)
		cache[fmt.Sprintf("%s-%s", neighbor, to)] = res
		totalPaths += res
	}

	return totalPaths
}

func part2(devices map[string][]string) int {
	svrfft := numberOfPaths(devices, "svr", "fft")
	srvdac := numberOfPaths(devices, "svr", "dac")
	fftdac := numberOfPaths(devices, "fft", "dac")
	dacfft := numberOfPaths(devices, "dac", "fft")
	fftout := numberOfPaths(devices, "fft", "out")
	dacout := numberOfPaths(devices, "dac", "out")

	return svrfft*fftdac*dacout + srvdac*dacfft*fftout
}

func main() {
	devices, err := parse("data/p11-input.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Part 1:", numberOfPaths(devices, "you", "out"))
	fmt.Println("Part 2:", part2(devices))
}
