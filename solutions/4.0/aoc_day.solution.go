package main

import (
	"bufio"
	"os"
	"strings"
)

func getNumOfNeighborOnes(matrix [][]int, x int, y int) int {
	count := 0
	directions := [][]int{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1}, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}
	for _, dir := range directions {
		newX := x + dir[0]
		newY := y + dir[1]
		if newX >= 0 && newX < len(matrix) && newY >= 0 && newY < len(matrix[0]) {
			if matrix[newX][newY] == 1 {
				count++
			}
		}
	}
	return count
}

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var sum int = 0
	var matrix [][]int

	for scanner.Scan() {
		currentLine := scanner.Text()
		var row []int

		for _, char := range strings.Split(currentLine, "") {
			if char == "." {
				row = append(row, 0)
			} else {
				row = append(row, 1)
			}
		}
		matrix = append(matrix, row)
	}

	var cellsWithFewNeighborCoordinates [][2]int

	for {
		cellsWithFewNeighborCoordinates = [][2]int{}
		foundAny := false

		for x := 0; x < len(matrix); x++ {
			for y := 0; y < len(matrix[x]); y++ {
				if matrix[x][y] == 1 {
					neighbors := getNumOfNeighborOnes(matrix, x, y)
					if neighbors < 4 {
						sum += 1
						println("Cell at (", x, ",", y, ") has", neighbors, "neighbors")
						cellsWithFewNeighborCoordinates = append(cellsWithFewNeighborCoordinates, [2]int{x, y})
						foundAny = true
					}
				}
			}
		}

		if !foundAny {
			break
		}

		for _, coord := range cellsWithFewNeighborCoordinates {
			matrix[coord[0]][coord[1]] = 0
		}
	}

	println("Sum: ", sum)
}
