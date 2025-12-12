package main

import (
	"bufio"
	"os"
)

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var largestInLine int = 0
	var sum int = 0

	const targetNumLen = 12

	for scanner.Scan() {
		currentLine := scanner.Text()
		n := len(currentLine)

		// Greedy approach: pick the largest digit at each step
		var result []byte
		startPos := 0

		for digitsNeeded := targetNumLen; digitsNeeded > 0; digitsNeeded-- {
			// Find the largest digit in the range [startPos, n-digitsNeeded]
			// We need at least digitsNeeded positions remaining to form the number
			maxDigit := byte('0' - 1)
			maxPos := -1

			endPos := n - digitsNeeded + 1
			for i := startPos; i < endPos; i++ {
				if currentLine[i] > maxDigit {
					maxDigit = currentLine[i]
					maxPos = i
				}
			}

			if maxPos == -1 {
				break
			}

			result = append(result, maxDigit)
			startPos = maxPos + 1
		}

		// Convert result to integer
		if len(result) == targetNumLen {
			var num int = 0
			for _, b := range result {
				digit := int(b - '0')
				num = num*10 + digit
			}
			largestInLine = num
		}

		sum += largestInLine
		largestInLine = 0
	}

	println("Sum: ", sum)
}
