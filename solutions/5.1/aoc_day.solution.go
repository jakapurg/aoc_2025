package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var ranges [][2]int
	var queryNums []int
	var line string
	var listActive bool = false
	var result int = 0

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
		} else {
			num, _ := strconv.Atoi(line)
			queryNums = append(queryNums, num)
		}
	}

	// Check each query number against all ranges
	for _, queryNum := range queryNums {
		for _, rng := range ranges {
			if queryNum >= rng[0] && queryNum <= rng[1] {
				result += 1
				break
			}
		}
	}

	println("Result:", result)
}
