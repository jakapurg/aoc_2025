package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func isMistake(s string) bool {
	n := len(s)
	for l := 1; l <= n/2; l++ {
		if n%l != 0 {
			continue
		}
		p := s[:l]
		ok := true
		for i := l; i < n; i += l {
			if s[i:i+l] != p {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var sum int = 0

	for scanner.Scan() {
		currentLine := scanner.Text()

		// Split string into parts by comma
		parts := strings.Split(currentLine, ",")

		for _, part := range parts {
			// Split each part by hyphen to get the two numbers
			numbers := strings.Split(part, "-")
			var firstNum, _ = strconv.Atoi(numbers[0])
			var secondNum, _ = strconv.Atoi(numbers[1])
			for firstNum <= secondNum {
				if isMistake(strconv.Itoa(firstNum)) {
					sum += firstNum
				}

				firstNum++

			}
		}

	}

	println("Sum of mistakes: ", sum)

}
