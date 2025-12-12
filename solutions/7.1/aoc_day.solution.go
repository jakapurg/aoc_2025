package main

import (
	"bufio"
	"os"
)

func printField(text []string) {
	for _, line := range text {
		println(line)
	}
}

func printFieldBytes(text [][]byte) {
	for _, line := range text {
		println(string(line))
	}
}

func findCharInString(line []byte, pattern byte) int {
	for i := 0; i < len(line); i++ {
		if line[i] == pattern {
			return i
		}
	}
	return -1
}

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	var text [][]byte
	for scanner.Scan() {
		text = append(text, []byte(scanner.Text()))
	}

	// Create a values matrix to store numeric values
	values := make([][]int, len(text))
	for i := range values {
		values[i] = make([]int, len(text[0]))
	}

	var positionToS int = -1
	var splitCount int = 0

	// Find S and initialize
	positionToS = findCharInString(text[0], 'S')
	println("Position of S:", positionToS)
	if positionToS != -1 {
		values[0][positionToS] = 1 // S starts with value 1
	}

	// Process row by row, including moving to the final row
	for i := 0; i < len(text)-1; i++ {
		// Create a fresh nextRowMods for this iteration (don't copy existing values)
		nextRowMods := make([]int, len(text[i]))

		// Process all positions with values in current row
		for j := 0; j < len(text[i]); j++ {
			if values[i][j] > 0 {
				currentVal := values[i][j]

				if text[i+1][j] == '.' {
					// Empty space: add current value (don't overwrite)
					nextRowMods[j] += currentVal

				} else if text[i+1][j] == '^' {
					// Split: add value to left and right neighbors
					splitCount++

					// Add to left neighbor
					if j > 0 {
						nextRowMods[j-1] += currentVal
					}

					// Add to right neighbor
					if j < len(text[i])-1 {
						nextRowMods[j+1] += currentVal
					}

				} else {
					// Regular propagation: add to existing value
					nextRowMods[j] += currentVal
				}
			}
		}

		// Apply all modifications to next row
		copy(values[i+1], nextRowMods)
	}

	// Print with position numbers
	println("Position: ", "0 1 2 3 4 5 6 7 8 9 10 11 12 13 14")
	for i := 0; i < len(text); i++ {
		print("Row", i, " grid: ")
		for _, ch := range text[i] {
			print(string(ch), " ")
		}
		println()
		print("Row", i, " vals: ")
		for _, v := range values[i] {
			if v > 0 {
				print(v, " ")
			} else {
				print(". ")
			}
		}
		println()
	}

	// Sum all values for last row
	var totalSum int = 0
	for _, val := range values[len(values)-1] {
		totalSum += val
	}

	println("Total Sum:", totalSum)
}
