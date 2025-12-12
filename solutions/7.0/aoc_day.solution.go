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
			// Found a match at position i
			return i
		}
	}
	return -1
}

func findCharOccurances(line []byte, pattern byte) []int {
	var positions []int
	for i := 0; i < len(line); i++ {
		if line[i] == pattern {
			// Found a match at position i
			positions = append(positions, i)
		}
	}
	return positions
}

func moveDown(index int, nextLine []byte, splitCount *int) []byte {
	println("Moving down from:", index)
	println("Current char:", string(nextLine[index]))
	if nextLine[index] == '.' {
		nextLine[index] = '|'
		println("Moved down to:", index)
	} else if nextLine[index] == '^' {
		(*splitCount)++
		nextLine[index-1] = '|'
		nextLine[index+1] = '|'
	}

	return nextLine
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
	var positionToS int = -1
	var positions []int
	var splitCount int = 0

	var paths [][]int

	for i, line := range text {
		println("Step: ", i)
		printFieldBytes(text)
		if i == 0 {
			// Find S in line
			positionToS = findCharInString(line, 'S')
			println("Position of S:", positionToS)
			if positionToS != -1 {
				paths = append(paths, []int{positionToS})
				text[i+1] = moveDown(positionToS, text[i+1], &splitCount)
				println("After moving down:")
				printFieldBytes(text)
			} else {
				println("S not found in the first line")
			}
		} else {
			if i+1 >= len(text) {
				break
			}
			positions = findCharOccurances(line, '|')

			for _, pos := range positions {

				text[i+1] = moveDown(pos, text[i+1], &splitCount)
			}
		}

	}

	println("Total splits:", splitCount)
}
