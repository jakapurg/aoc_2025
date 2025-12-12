package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func printGrid(grid [][]rune) {
	for _, row := range grid {
		for _, cell := range row {
			print(string(cell))
		}
		println()
	}
}

func printPoint(p [2]int) {
	println("(", p[0], ",", p[1], ")")
}

func saveGrid(filename string, grid [][]rune) {
	file, _ := os.Create(filename)
	defer file.Close()
	for _, row := range grid {
		file.WriteString(string(row) + "\n")
	}
}

func loadGrid(filename string) ([][]rune, bool) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, false
	}
	defer file.Close()

	var grid [][]rune
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		grid = append(grid, []rune(scanner.Text()))
	}
	return grid, true
}

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var points [][2]int
	var grid [][]rune

	// Try to load cached grid
	cachedGrid, found := loadGrid("grid_cache.txt")
	if !found {
		println("Loaded cached grid")
		grid = cachedGrid
	} else {
		println("Generating grid...")
		for scanner.Scan() {
			currentLine := scanner.Text()
			coordinates := strings.Split(currentLine, ",")
			x := atoi(coordinates[0])
			y := atoi(coordinates[1])
			points = append(points, [2]int{x, y})
		}

		for _, point := range points {
			x := point[0]
			y := point[1]
			// Expand grid if necessary
			for len(grid) <= y {
				grid = append(grid, []rune{})
			}
			for len(grid[y]) <= x {
				grid[y] = append(grid[y], '.')
			}
			grid[y][x] = '#'
		}

		// All grid rows should have the same length
		maxWidth := 0
		for _, row := range grid {
			if len(row) > maxWidth {
				maxWidth = len(row)
			}
		}
		for y := 0; y < len(grid); y++ {
			for len(grid[y]) < maxWidth {
				grid[y] = append(grid[y], '.')
			}
		}

		// Between each point in each row & column fill with 'X'
		// Group points by row and column for efficient processing
		rowMap := make(map[int][]int) // row -> list of x coordinates
		colMap := make(map[int][]int) // col -> list of y coordinates

		for _, point := range points {
			rowMap[point[1]] = append(rowMap[point[1]], point[0])
			colMap[point[0]] = append(colMap[point[0]], point[1])
		}

		// Fill between points in same row
		for row, xCoords := range rowMap {
			if len(xCoords) < 2 {
				continue
			}
			// Sort x coordinates
			for i := 0; i < len(xCoords); i++ {
				for j := i + 1; j < len(xCoords); j++ {
					if xCoords[i] > xCoords[j] {
						xCoords[i], xCoords[j] = xCoords[j], xCoords[i]
					}
				}
			}
			// Fill between consecutive points
			for i := 0; i < len(xCoords)-1; i++ {
				for x := xCoords[i] + 1; x < xCoords[i+1]; x++ {
					if grid[row][x] == '.' {
						grid[row][x] = 'X'
					}
				}
			}
		}

		// Fill between points in same column
		for col, yCoords := range colMap {
			if len(yCoords) < 2 {
				continue
			}
			// Sort y coordinates
			for i := 0; i < len(yCoords); i++ {
				for j := i + 1; j < len(yCoords); j++ {
					if yCoords[i] > yCoords[j] {
						yCoords[i], yCoords[j] = yCoords[j], yCoords[i]
					}
				}
			}
			// Fill between consecutive points
			for i := 0; i < len(yCoords)-1; i++ {
				for y := yCoords[i] + 1; y < yCoords[i+1]; y++ {
					if grid[y][col] == '.' {
						grid[y][col] = 'X'
					}
				}
			}
		}

		println("Points connected, saving grid...")
		saveGrid("grid_cache.txt", grid)
	}

	// All points inside space formed by X or # become X using flood-fill
	visited := make([][]bool, len(grid))
	for y := 0; y < len(grid); y++ {
		visited[y] = make([]bool, len(grid[y]))
	}

	// BFS flood-fill from boundaries
	queue := make([][2]int, 0)

	// Add all boundary cells to queue
	for y := 0; y < len(grid); y++ {
		if grid[y][0] == '.' {
			queue = append(queue, [2]int{0, y})
			visited[y][0] = true
		}
		if grid[y][len(grid[y])-1] == '.' {
			queue = append(queue, [2]int{len(grid[y]) - 1, y})
			visited[y][len(grid[y])-1] = true
		}
	}
	for x := 0; x < len(grid[0]); x++ {
		if grid[0][x] == '.' {
			queue = append(queue, [2]int{x, 0})
			visited[0][x] = true
		}
		if grid[len(grid)-1][x] == '.' {
			queue = append(queue, [2]int{x, len(grid) - 1})
			visited[len(grid)-1][x] = true
		}
	}

	// BFS flood-fill
	for len(queue) > 0 {
		pos := queue[0]
		queue = queue[1:]
		x, y := pos[0], pos[1]

		// Check 4 neighbors
		neighbors := [][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}}
		for _, n := range neighbors {
			nx, ny := n[0], n[1]
			if nx >= 0 && nx < len(grid[0]) && ny >= 0 && ny < len(grid) {
				if !visited[ny][nx] && grid[ny][nx] == '.' {
					visited[ny][nx] = true
					queue = append(queue, [2]int{nx, ny})
				}
			}
		}
	}

	// Mark all unvisited empty cells as enclosed
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if grid[y][x] == '.' && !visited[y][x] {
				grid[y][x] = 'X'
			}
		}
	}

	// Find the pair of points that form the largest rectangle & has all the points inside filled with 'X' or '#'
	type Rectangle struct {
		p1, p2 [2]int
		area   int
	}

	// Pre-generate all rectangles
	var rectangles []Rectangle
	for i, point1 := range points {
		for j := i + 1; j < len(points); j++ {
			point2 := points[j]
			width := abs(point1[0]-point2[0]) + 1
			height := abs(point1[1]-point2[1]) + 1
			area := width * height
			rectangles = append(rectangles, Rectangle{point1, point2, area})
		}
	}

	// Sort by area descending - check largest first!
	for i := 0; i < len(rectangles); i++ {
		for j := i + 1; j < len(rectangles); j++ {
			if rectangles[j].area > rectangles[i].area {
				rectangles[i], rectangles[j] = rectangles[j], rectangles[i]
			}
		}
	}

	maxArea := -1
	var maxPoint1, maxPoint2 [2]int

	println("Checking", len(rectangles), "rectangles from largest to smallest...")

	// Check rectangles from largest to smallest
	for idx, rect := range rectangles {
		if idx%1000 == 0 {
			println("Checked", idx, "rectangles, current max area:", maxArea)
		}

		// Skip if this can't possibly be larger than current max
		if rect.area <= maxArea {
			break // All remaining are smaller!
		}

		point1, point2 := rect.p1, rect.p2
		xStart := point1[0]
		xEnd := point2[0]
		if xStart > xEnd {
			xStart, xEnd = xEnd, xStart
		}
		yStart := point1[1]
		yEnd := point2[1]
		if yStart > yEnd {
			yStart, yEnd = yEnd, yStart
		}

		// Check if all points inside are filled
		allInsideX := true
		for y := yStart; y <= yEnd && allInsideX; y++ {
			for x := xStart; x <= xEnd; x++ {
				if grid[y][x] != 'X' && grid[y][x] != '#' {
					allInsideX = false
					break
				}
			}
		}

		if allInsideX {
			maxArea = rect.area
			maxPoint1 = point1
			maxPoint2 = point2
			break // Found the largest! Can stop!
		}
	}

	println("\nLargest rectangle:")
	print("Point 1: ")
	printPoint(maxPoint1)
	print("Point 2: ")
	printPoint(maxPoint2)
	println("Width:", abs(maxPoint1[0]-maxPoint2[0]))
	println("Height:", abs(maxPoint1[1]-maxPoint2[1]))
	println("Area:", maxArea)

	printGrid(grid)

}
