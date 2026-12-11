package main

import (
	"container/heap"
	"log"
	"os"
	"strings"

	priorityqueue "github.com/njaros/priority_queue"
)

type point struct {
	parent *point
	x int
	y int
	value int
	cost int
}

func newPoint(x, y, value, cost int, parent *point) point {
	return point{parent, x, y, value, cost}
}

func (p point) Priority() int {
	return p.value
}

func absInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (p point) ManDist(o [2]int) int {
	return absInt(p.x - o[0]) + absInt(p.y - o[1])
}

func manDist(a, b [2]int) int {
	return absInt(a[0] - b[0]) + absInt(a[1] - b[1])
}

func (p point) Cmp(o priorityqueue.Item) bool {
	return p.Priority() < o.Priority()
}

type aStar struct {
	start point
	goal point
	open priorityqueue.PriorityQueue[point]
	close map[[2]int]*point
	grid *[][]byte
}

func newAStart(start point, goal point, grid *[][]byte) aStar {
	return aStar{start, goal, priorityqueue.PriorityQueue[point]{}, make(map[[2]int]*point), grid}
}

func (a *aStar) fillOpenWithNeighbors(p *point) {
	g := *(a.grid)
	for _, pos := range [4][2]int{{p.x - 1, p.y}, {p.x + 1, p.y}, {p.x, p.y - 1}, {p.x, p.y + 1}} {
		if pos[0] > 0 && pos[1] > 0 && pos[0] < len(g[0]) && pos[1] < len(g) {
			if g[pos[1]][pos[0]] != '#' {
				pt, found := a.close[pos]
				if !found || found && pt.cost > p.cost + 1 {
					heap.Push(&a.open, newPoint(pos[0], pos[1], p.cost + 1 + a.goal.ManDist(pos), p.cost + 1, p))
				}
			}
		}
	}
}

func (a *aStar) Resolve() *point {
	current := &(a.start)
	for current.x != a.goal.x || current.y != a.goal.y {
		a.fillOpenWithNeighbors(current)
		a.close[[2]int{current.x, current.y}] = current
		pt := heap.Pop(&a.open).(point)
		current = &pt
	}
	return current
}

func getCuts(grid [][]byte) []int {
	cuts := []int{}
	var toCut bool
	for x := 1; x < len(grid[0]) - 1; x++ {
		toCut = true
		for y := range len(grid) {
			if grid[y][x] != '#' {
				toCut = false
				break
			}
		}
		if toCut {
			cuts = append(cuts, x)
		}
	}
	return cuts
}

func cut(grid [][]byte, start, end int) [][]byte {
	cutted := make([][]byte, 0, len(grid))
	for y := range len(grid) {
		cutted = append(cutted, grid[y][start:end])
	}
	return cutted
}

func main() {
	bytes, err := os.ReadFile("days/day10/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	res := 1
	mazes := strings.Split(string(bytes), "\n\n")

	for _, m := range mazes {
		sum := 0
		grid := make([][]byte, 0, 100)
		for _, line := range strings.Split(m, "\n") {
			grid = append(grid, []byte(line))
		}
		cuts := getCuts(grid)
		cutted := make([][][]byte, 0, 1)
		start := 0
		for _, xCut := range cuts {
			cutted = append(cutted, cut(grid, start, xCut))
			start = xCut
		}
		cutted = append(cutted, cut(grid, start, len(grid[0]) - 1))

		for _, c := range cutted {
			w := len(c[0])
			h := len(c)
			solver := newAStart(newPoint(1, 1, manDist([2]int{1, 1}, [2]int{w - 1, h - 2}), 0, nil), newPoint(w - 1, h - 2, 0, 0, nil), &c)
			pt := solver.Resolve()
			count := 0
			for pt.parent != nil {
				count += 1
				pt = pt.parent
			}
			sum += count
		}
		res *= sum
	}
	log.Print("P1 = ", res)
}
