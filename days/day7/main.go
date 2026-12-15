package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strings"
)

const (
	EPSILON = 0.00001
)

func growthToFit(row *[]float64, size int) {
	fitLen := size - len(*row)
	*row = append(*row, make([]float64, fitLen)...)
}

func getLabelIndex(label string, m *map[string]int, index *int) int {
	if idx, found := (*m)[label]; found {
		return idx
	}
	(*m)[label] = *index
	*index++
	return *index - 1
}

func buildMatrixes(input []byte) (map[string]int, [][]float64, [][2]float64) {
	mapping := make(map[string]int)
	lines := strings.Split(string(input), "\n")
	labels := make([][]float64, 0, len(lines))
	constants := make([][2]float64, 0, len(lines))
	index := 0
	for _, line := range strings.Split(string(input), "\n") {
		words := strings.Split(line, " ")
		var labelA, labelB, labelC string
		var x, y float64
		switch words[2] {
			case "between": {
				fmt.Sscanf(line, "%s is between %s and %s", &labelA, &labelB, &labelC)
				indexA := getLabelIndex(labelA, &mapping, &index)
				indexB := getLabelIndex(labelB, &mapping, &index)
				indexC := getLabelIndex(labelC, &mapping, &index)
				labels = append(labels, make([]float64, index))
				labels[len(labels)-1][indexA] = 2
				labels[len(labels)-1][indexB] = -1
				labels[len(labels)-1][indexC] = -1
				constants = append(constants, [2]float64{0, 0})
			}
			case "at": {
				fmt.Sscanf(line, "%s is at %f,%f", &labelA, &x, &y)
				indexA := getLabelIndex(labelA, &mapping, &index)
				labels = append(labels, make([]float64, index))
				labels[len(labels)-1][indexA] = 1
				constants = append(constants, [2]float64{x, y})
			}
			default: {
				fmt.Sscanf(line, "%s is %f,%f from %s", &labelA, &x, &y, &labelB)
				indexA := getLabelIndex(labelA, &mapping, &index)
				indexB := getLabelIndex(labelB, &mapping, &index)
				labels = append(labels, make([]float64, index))
				labels[len(labels)-1][indexA] = 1
				labels[len(labels)-1][indexB] = -1
				constants = append(constants, [2]float64{x, y})			
			}
		}
	}
	for i := 0; i < len(labels); i++ {
		growthToFit(&(labels[i]), len(mapping))
	}

	return mapping, labels, constants
}

func swap(labels *[][]float64, constants *[][2]float64, i, j int) {
	if i == j {
		return
	}
	l := *labels
	c := *constants
	l[i], l[j] = l[j], l[i]
	c[i], c[j] = c[j], c[i]
}

// If the element at index < EPSILON, it becomes 0 and index is returned
func getNonZeroIdx(row *[]float64) int {
	r := *row
	for i := 0; i < len(r); i++ {
		if math.Abs(r[i]) < EPSILON {
			r[i] = 0
		} else {
			return i
		}
	}
	return len(r)
}

func divide(labelRow *[]float64, constantRow *[2]float64, dividor float64) {
	l := *labelRow
	for i := 0; i < len(l); i++ {
		l[i] = l[i] / dividor
	}
	constantRow[0] /= dividor
	constantRow[1] /= dividor
}

func rowSub(row *[]float64, by []float64, constRow *[2]float64, constBy [2]float64, factor float64) {
	r := *row
	for i := 0; i < len(r); i++ {
		r[i] = r[i] - factor * by[i]
	}	
	constRow[0] = constRow[0] - factor * constBy[0]
	constRow[1] = constRow[1] - factor * constBy[1]
}

func subUpDown(rowIdx, colIdx int, labels *[][]float64, constants *[][2]float64) {
	l := *labels
	c := *constants
	for idx := 0; idx < len(l); idx++ {
		if idx != rowIdx {
			factor := l[idx][colIdx]
			rowSub(&(l[idx]), l[rowIdx], &(c[idx]), c[rowIdx], factor)
		}
	}
}

func reducedRowEchelonForm(labels *[][]float64, constants *[][2]float64) {
	l := *labels
	c := *constants
	h := len(l)
	if h == 0 {
		return
	}
	w := len(l[0])
	for rowIdx := 0; rowIdx < h; rowIdx++ {
		//swaping
		nonZero := getNonZeroIdx(&(l[rowIdx]))
		toSwap := rowIdx
		for nextIdx := rowIdx + 1; nextIdx < h; nextIdx++ {
			nextNonZero := getNonZeroIdx(&(l[nextIdx]))
			if nextNonZero < nonZero {
				toSwap = nextIdx
				nonZero = nextNonZero
			}
		}
		if nonZero == w {
			break
		}
		swap(labels, constants, rowIdx, toSwap)
		divideBy := l[rowIdx][nonZero]
		divide(&(l[rowIdx]), &(c[rowIdx]), divideBy)
		subUpDown(rowIdx, nonZero, labels, constants)
	}
}

func main() {
	bytes, err := os.ReadFile("days/day7/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	labelColumnMapping, labelMatrix, constantMatrix := buildMatrixes(bytes)
	reducedRowEchelonForm(&labelMatrix, &constantMatrix)
	shovelCol := labelColumnMapping["SHOVEL"]
	xCol := labelColumnMapping["X"]
	for i := 0; i < len(labelMatrix); i++ {
		if labelMatrix[i][shovelCol] == 1 {
			log.Printf("shovel: %d,%d", int(constantMatrix[i][0]), int(constantMatrix[i][1]))
		}
		if labelMatrix[i][xCol] == 1 {
			log.Printf("X: %d,%d", int(constantMatrix[i][0]), int(constantMatrix[i][1]))
		}
	}
}
