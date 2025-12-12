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

	var zeros int = 0

	var spinNum int = 0
	var largestInLine int = 0

	var charsHolder []byte
	var currentLetter byte

	for scanner.Scan() {
		currentLine := scanner.Text()
		charsHolder = append(charsHolder, currentLine[0])

		for j := 1; j < len(currentLine); j++ {
			currentLetter = currentLine[j]

			println("Current Letter:", string(currentLetter))

			charsHolder = append(charsHolder, currentLetter)

			// array of bytes to integer
			var num int = 0
			for _, b := range charsHolder {
				if b < '0' || b > '9' {
					continue
				}
				num = num*10 + int(b-'0')
			}
			println("Number:", num)

			if num > largestInLine {
				largestInLine = num
			}

			charsHolder = charsHolder[:0]

		}

	}

	println("Spins: ", spinNum)
	println("Zeros: ", zeros)

}
