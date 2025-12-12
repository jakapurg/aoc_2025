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

	var result int = 0
	var values [][]int

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		if len(line) > 0 && line[0] >= '0' && line[0] <= '9' {
			parts := strings.Fields(line)

			for i, part := range parts {
				if len(values) <= i {
					values = append(values, []int{})
				}
				num, _ := strconv.Atoi(part)

				values[i] = append(values[i], num)
			}

		} else {

			parts := strings.Fields(line)
			var tmpResult int = 0
			for i, part := range parts {
				tmpResult = 0
				valuesInOperation := values[i]

				if part == "*" {
					// Perform multiplication on valuesInOperation
					tmpResult = 1
					for _, val := range valuesInOperation {
						println("Multiplying by:", val)
						tmpResult *= val
					}
				} else if part == "+" {
					// Perform addition on valuesInOperation
					for _, val := range valuesInOperation {
						println("Adding:", val)
						tmpResult += val
					}

				}
				result += tmpResult
			}
			println("Temporary Result:", tmpResult)

		}
	}

	println("Result:", result)
}
