package main

import (
	"bufio"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func mustAtoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

func printPoint(p [3]int) {
	println("(", p[0], ",", p[1], ",", p[2], ")")
}

type Edge struct {
	i, j     int
	distance float64
}

func getCircuitIndex(circuits [][]int, pointIndex int) int {
	for ci, circuit := range circuits {
		for _, pi := range circuit {
			if pi == pointIndex {
				return ci
			}
		}
	}
	return -1
}

func addToCircuit(circuits *[][]int, pointIndex int, connectedPointIndex int) {
	// Check if pointIndex is already in a circuit
	var circuitIndexA int = -1
	for i, circuit := range *circuits {
		for _, pi := range circuit {
			if pi == pointIndex {
				circuitIndexA = i
				break
			}
		}
		if circuitIndexA != -1 {
			break
		}
	}

	// Check if connectedPointIndex is already in a circuit
	var circuitIndexB int = -1
	for i, circuit := range *circuits {
		for _, pi := range circuit {
			if pi == connectedPointIndex {
				circuitIndexB = i
				break
			}
		}
		if circuitIndexB != -1 {
			break
		}
	}

	if circuitIndexA == -1 && circuitIndexB == -1 {
		// Neither point is in a circuit, create new circuit
		*circuits = append(*circuits, []int{pointIndex, connectedPointIndex})
	} else if circuitIndexA == -1 {
		// Only connectedPointIndex is in a circuit, add pointIndex to it
		(*circuits)[circuitIndexB] = append((*circuits)[circuitIndexB], pointIndex)
	} else if circuitIndexB == -1 {
		// Only pointIndex is in a circuit, add connectedPointIndex to it
		(*circuits)[circuitIndexA] = append((*circuits)[circuitIndexA], connectedPointIndex)
	} else if circuitIndexA == circuitIndexB {
		// Both are in the same circuit, nothing to do
		return
	} else {
		// Both are in different circuits, merge them
		(*circuits)[circuitIndexA] = append((*circuits)[circuitIndexA], (*circuits)[circuitIndexB]...)
		// Remove the second circuit
		*circuits = append((*circuits)[:circuitIndexB], (*circuits)[circuitIndexB+1:]...)
	}
}

func main() {
	file, _ := os.Open("reports.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	var points [][3]int
	var line string
	var circuits [][]int
	for scanner.Scan() {
		line = scanner.Text()
		point := strings.Split(line, ",")
		points = append(points, [3]int{
			mustAtoi(point[0]),
			mustAtoi(point[1]),
			mustAtoi(point[2]),
		})
	}

	// Initialize each point as its own circuit
	for i := 0; i < len(points); i++ {
		circuits = append(circuits, []int{i})
	}

	// Pre-compute all distances
	var edges []Edge
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			distance := 0.0
			for d := 0; d < 3; d++ {
				diff := points[i][d] - points[j][d]
				distance += float64(diff * diff)
			}
			distance = math.Sqrt(distance)
			edges = append(edges, Edge{i, j, distance})
		}
	}

	// Sort edges by distance
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].distance < edges[j].distance
	})

	// Track which pairs have been directly connected
	connected := make(map[[2]int]bool)
	var lastEdge Edge

	// Process edges in order of increasing distance
	for _, edge := range edges {
		if connected[[2]int{edge.i, edge.j}] {
			continue
		}

		circuitI := getCircuitIndex(circuits, edge.i)
		circuitJ := getCircuitIndex(circuits, edge.j)

		if circuitI != -1 && circuitJ != -1 && circuitI != circuitJ {
			connected[[2]int{edge.i, edge.j}] = true
			addToCircuit(&circuits, edge.i, edge.j)
			lastEdge = edge

			if len(circuits) == 1 {
				break
			}
		}
	}

	println("\nLast connection that completed the circuit:")
	printPoint(points[lastEdge.i])
	print(" to ")
	printPoint(points[lastEdge.j])
	println(" with result ", points[lastEdge.i][0]*points[lastEdge.j][0])

	// Print circuits with the most points
	println("\nFinal Circuits:")
	sort.Slice(circuits, func(i, j int) bool {
		return len(circuits[i]) > len(circuits[j])
	})
	/*for i, circuit := range circuits {
		println("Circuit ", i, " with ", len(circuit), " points:")
		for _, pi := range circuit {
			printPoint(points[pi])
		}
	}*/
	result := 1
	for _, circuit := range circuits[:3] {
		result *= len(circuit)
	}

	println("\nResult (product of sizes of top 3 circuits): ", result)
}
