package main

import (
	"bufio"
	"os"
	"strconv"
)

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	var i int = 50
	var zeros int = 0
	var currentNum int
	var spinNum int = 0

	for scanner.Scan() {
		currentLine := scanner.Text()

		currentNum, _ = strconv.Atoi(currentLine[1:])

		println("Current Num: ", currentNum)

		if currentLine[0] == 'L' {
			println("Moving Left from", i, "by", currentNum)
			// Move left one click at a time and count zeros
			for step := 0; step < currentNum; step++ {
				i--
				if i < 0 {
					i = 99
				}
				if i == 0 {
					zeros++
					println("Hit 0")
				}
			}
		} else {
			println("Moving Right from", i, "by", currentNum)
			// Move right one click at a time and count zeros
			for step := 0; step < currentNum; step++ {
				i++
				if i >= 100 {
					i = 0
				}
				if i == 0 {
					zeros++
					println("Hit 0")
				}
			}
		}

		spinNum++
		println("Final position:", i)
		println("_________")
	}

	println("Spins: ", spinNum)
	println("Zeros: ", zeros)

}
