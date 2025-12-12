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

		currentNumNormalized := currentNum % 100

		if currentLine[0] == 'L' {
			i = i - currentNumNormalized
			if i < 0 {
				i = 100 + i
			}
		} else {
			i = i + currentNumNormalized
			if i >= 100 {
				i = i - 100
			}
		}

		i = i % 100

		if i == 0 {
			zeros++
		}
		spinNum++
		println(i)
	}

	println("Spins: ", spinNum)
	println("Zeros: ", zeros)

}
