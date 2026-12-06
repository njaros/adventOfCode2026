package main

import (
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func insert(m *map[int]map[int]bool, id int, otherId int) {
	if ids, ok := (*m)[id]; ok {
		ids[otherId] = true
	} else {
		(*m)[id] = make(map[int]bool)
		(*m)[id][otherId] = true
	}
	if ids, ok := (*m)[otherId]; ok {
		ids[id] = true
	} else {
		(*m)[otherId] = make(map[int]bool)
		(*m)[otherId][id] = true
	}
}

func cut(m *map[int]map[int]bool, a int, b int) {
	delete((*m)[a], b)
	delete((*m)[b], a)
}

func getOne(m map[int]map[int]bool) int {
	for k := range m {
		return k
	}
	return 0
}

func getNext(m *map[int]map[int]bool, current int, previous int, dir int) (int, int) {
	for k := range (*m)[current] {
		if k != previous {
			l := len((*m)[k])
			if l == 3 {
				return k, dir
			}
			if l == 2 {
				return k, dir + 1
			}
		}
	}
	return 0, 0
}

func prepareNextBorder(g *[][]int, m *map[int]map[int]bool, current int, previous int, border int) (int, int) {
	grid := *g
	lights := *m
	next, _ := getNext(m, current, previous, 0)
	grid[border][border + 2] = next
	for k := range lights[current] {
		if k != next && k != previous {
			grid[border + 1][border + 1] = k
			break
		}
	}
	for k := range lights[next] {
		if len(lights[k]) == 4 {
			grid[border + 1][border + 2] = k
			break
		}
	}

	return next, current
}

func fillGrid(g *[][]int, m *map[int]map[int]bool, s *map[int]bool, border int) {
	grid := *g
	lights := *m
	set := *s
	var startCorner int
	var previous int
	var current int
	var next int
	var pos [2]int

	dirs := [4][2]int{ {0, 1}, {1, 0}, {0, -1}, {-1, 0} }

	dir := 0

	if border == 0 {
		for k := range set {
			if len(lights[k]) == 2 {
				startCorner = k
				break
			}
		}
		current, _ = getNext(m, startCorner, -1, 0)
		grid[border][border] = startCorner
		grid[border][border + 1] = current
	} else {
		startCorner = grid[border][border]
		current = grid[border][border + 1]
	}

	previous = startCorner

	if border < (len(grid) / 2) - 1 {
		current, previous = prepareNextBorder(g, m, current, previous, border)
		pos = [2]int{border, border + 3}
	} else {
		pos = [2]int{border, border + 2}
	}

	for grid[pos[0]][pos[1]] != startCorner {
		next, dir = getNext(m, current, previous, dir)
		grid[pos[0]][pos[1]] = next
		pos[0] += dirs[dir][0]
		pos[1] += dirs[dir][1]
		previous = current
		current = next
	}
}

func find(g [][]int, id int) (int, int) {
	y := 0
	x := 0

	for ;y < len(g); y++ {
		for ;x < len(g[0]); x++ {
			if g[y][x] == id {
				return x, y
			}
		}
		x = 0
	}
	return 0, 0
}

func main() {
	bytes, err := os.ReadFile("./days/day6/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	lights := make(map[int]map[int]bool)
	for _, line := range strings.Split(string(bytes), "\n") {
		separated := strings.Split(line, "-")
		idList := strings.Split(separated[1], ",")
		id, _ := strconv.Atoi(separated[0])
		for _, i := range idList {
			otherId, _ := strconv.Atoi(i)
			insert(&lights, id, otherId)
		}
	}

	size := int(math.Sqrt(float64(len(lights))))
	grid := make([][]int, size)
	for i := range len(grid) {
		grid[i] = make([]int, size)
	}
	border := 0
	for len(lights) != 1 {
		toDelete := make(map[int]bool)
		toCut := [][2]int{}
		for k, v := range lights {
			if len(v) == 2 {
				toDelete[k] = true
			}
			if len(v) == 3 {
				for o := range v {
					if len(lights[o]) == 4 {
						toCut = append(toCut, [2]int{o, k})
						toDelete[k] = true
						break
					}
				}
			}
		}
		fillGrid(&grid, &lights, &toDelete, border)
		for k := range toDelete {
			delete(lights, k)
		}
		for _, tc := range toCut {
			cut(&lights, tc[0], tc[1])
		}
		border += 1
	}
	
	log.Printf("P1: %d", getOne(lights))

	x1, y1 := find(grid, 1)
	decalX := 47 - x1
	decalY := 30 - y1
	x2, y2 := find(grid, 2)
	x2026, y2026 := find(grid, 2026)
	log.Printf("[%d,%d] must equal [29,59]", x2 + decalX, y2 + decalY)
	log.Print("if the assertion above is wrong, rerun program until it's good")
	log.Printf("P2: %d,%d", x2026 + decalX, y2026 + decalY)
}