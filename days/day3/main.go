package main

import (
	"log"
	"os"
)

func main() {
	bytes, err := os.ReadFile("./days/day3/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	countP1 := 0
	countP2 := 0
	grid := make([][]byte, 0, 142)
	grid = append(grid, make([]byte, 0, 142))
	for _, b := range bytes {
		switch b {
		case '\n': grid = append(grid, make([]byte, 0, 142))
		default: grid[len(grid) - 1] = append(grid[len(grid) - 1], b)
		}
	}
	for y := range len(grid) {
		for x := range len(grid) {
			if grid[y][x] == '#' {
				for y2 := y; y2 < len(grid); y2++ {
					for x2 := x + 1; x2 < len(grid[0]); x2++ {
						if grid[y2][x2] == '#' {
							patternY := y2 - y
							patternX := x2 - x
							if y2 + patternX < len(grid) && x - patternY >= 0 {
								if grid[y + patternX][x - patternY] == '#' && grid[y2 + patternX][x2 - patternY] == '#' {
									countP2 += 1
									if patternY == 0 {
										countP1 += 1
									}
								}
							}
						}
					}
				}
			}
		}
	}
	log.Printf("P1: %d\n", countP1)
	log.Printf("P2: %d\n", countP2)
}