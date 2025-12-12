package main

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var ranges [][2]int
	var line string
	var listActive bool = false

	for scanner.Scan() {
		line = scanner.Text()

		if line == "" {
			listActive = true
			continue
		}

		if !listActive {
			parts := strings.Split(line, "-")

			if len(parts) == 2 {
				num1, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
				num2, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
				ranges = append(ranges, [2]int{num1, num2})
			}
		}
	}

	// Sort ranges by start position
	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i][0] < ranges[j][0]
	})

	// Merge overlapping ranges
	var merged [][2]int
	for _, r := range ranges {
		if len(merged) == 0 || merged[len(merged)-1][1] < r[0]-1 {
			// No overlap, add new range
			merged = append(merged, r)
		} else {
			// Overlap, merge
			if r[1] > merged[len(merged)-1][1] {
				merged[len(merged)-1][1] = r[1]
			}
		}
	}

	// Count total numbers in merged ranges
	var result int = 0
	for _, r := range merged {
		result += r[1] - r[0] + 1
	}

	println("Result:", result)
}
