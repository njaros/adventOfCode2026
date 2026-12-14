package main

import (
	"container/heap"
	"log"
	"os"
	"strings"

	priorityqueue "github.com/njaros/priority_queue"
)

const (
	UP = 0
	RIGHT = 1
	DOWN = 2
	LEFT = 3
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

func pow(a, b int) int {
	if b == 0 {
		return 1
	}
	return a * pow(a, b - 1)
}

func (p point) Cmp(o priorityqueue.Item) bool {
	return p.Priority() < o.Priority()
}

type aStar struct {
	start [2]int
	goal [2]int
	open priorityqueue.PriorityQueue[point]
	close map[[2]int]*point
	grid *[][]byte
}

func newAStar(start [2]int, goal [2]int, grid *[][]byte) aStar {
	return aStar{start, goal, priorityqueue.PriorityQueue[point]{}, make(map[[2]int]*point), grid}
}

func (a *aStar) fillOpenWithNeighbors(p *point) {
	g := *(a.grid)
	for _, pos := range [4][2]int{{p.x - 1, p.y}, {p.x + 1, p.y}, {p.x, p.y - 1}, {p.x, p.y + 1}} {
		if pos[0] >= 0 && pos[1] >= 0 && pos[0] < len(g[0]) && pos[1] < len(g) {
			if g[pos[1]][pos[0]] != '#' {
				pt, found := a.close[pos]
				if !found || found && pt.cost > p.cost + 1 {
					heap.Push(&a.open, newPoint(pos[0], pos[1], p.cost + 1 + manDist(a.goal, pos), p.cost + 1, p))
				}
			}
		}
	}
}

func (a *aStar) Resolve() *point {
	start := newPoint(a.start[0], a.start[1], manDist(a.start, a.goal), 0, nil)
	heap.Push(&a.open, start)
	for a.open.Len() > 0 {
		current := heap.Pop(&a.open).(point)
		if current.x == a.goal[0] && current.y == a.goal[1] {
			return &current
		}
		a.close[[2]int{current.x, current.y}] = &current
		a.fillOpenWithNeighbors(&current)
	}
	return nil
}

type Room struct {
	template [][]byte
	routes map[int]map[int]int
}

func newRoom(template [][]byte, mundane [][]byte) Room {
	// borderPos[UP] = pos for UP, borderPos[DOWN] = pos for DOWN, ...
	borderPos := [4][2]int{{9, 0}, {18, 9}, {9, 18}, {0, 9}}
	borders := [4]int{UP, RIGHT, DOWN, LEFT}
	routes := make(map[int]map[int]int)
	for i, borderA := range borders {
		for _, borderB := range borders[i+1:] {
			log.Print(borderA, borderB)
			solver := newAStar(borderPos[borderA], borderPos[borderB], &mundane)
			solvedPoint := solver.Resolve()
			if solvedPoint != nil {
				cost := 0
				for solvedPoint.parent != nil {
					cost += 1
					solvedPoint = solvedPoint.parent
				}
				if _, ok := routes[borderA]; !ok {
					routes[borderA] = make(map[int]int)
				}
				routes[borderA][borderB] = cost
			}
		}
	}

	return Room{template, routes}
}

func (r *Room) getRoute(from int, to int) (int, bool) {
	if routeFrom, ok := r.routes[from]; ok {
		if routeTo, ok := routeFrom[to]; ok {
			return routeTo, true
		}
	} else if routeTo, ok := r.routes[to]; ok {
		if routeFrom, ok := routeTo[from]; ok {
			return routeFrom, true
		}
	}
	return 0, false
}

func (r *Room) existRoute(from int, to int) bool {
	if routeFrom, ok := r.routes[from]; ok {
		if _, ok := routeFrom[to]; ok {
			return true
		}
	} else if routeTo, ok := r.routes[to]; ok {
		if _, ok := routeTo[from]; ok {
			return true
		}
	}
	return false
}

func (r *Room) mapRoutes(from int) map[int]int {
	routes := make(map[int]int)
	for _, to := range [4]int{UP, RIGHT, DOWN, LEFT} {
		if to != from {
			if dist, exist := r.getRoute(from, to); exist {
				routes[to] = dist
			}
		}
	}
	return routes
}

type pointRoom struct {
	parent *point
	x int
	y int
	from int
	value int
	cost int
}

func newPointRoom(x, y, from, value, cost int, parent *point) pointRoom {
	return pointRoom{parent, x, y, from, value, cost}
}

func (p pointRoom) Priority() int {
	return p.value
}

func (p pointRoom) Cmp(o priorityqueue.Item) bool {
	return p.Priority() < o.Priority()
}

type aStarRooms struct {
	rooms map[byte]Room
	recursion int
	template [][]byte
	start [2]int
	goal [2]int
	open priorityqueue.PriorityQueue[pointRoom]
	close map[[3]int]*pointRoom
}

func (a *aStarRooms) dist(b, c [2]int) int {
	return pow(19, a.recursion) * manDist(b, c)
}

func (a *aStarRooms) fillOpenWithNeighbors(pt *pointRoom) {
	room := a.rooms[a.template[pt.y][pt.x]]
	
}

func (a *aStarRooms) Resolve() *pointRoom {
	goalRoom := a.rooms[a.template[a.goal[1]][a.goal[0]]]
	if !(goalRoom.existRoute(LEFT, RIGHT) || goalRoom.existRoute(UP, RIGHT) || goalRoom.existRoute(DOWN, RIGHT)) {
		return nil
	}
	start := newPointRoom(a.start[0], a.start[1], LEFT, a.dist(a.start, a.goal), 0, nil)
	heap.Push(&a.open, start)
	for a.open.Len() > 0 {
		current := heap.Pop(&a.open).(point)
		if current.x == a.goal[0] && current.y == a.goal[1] {
			return &current
		}

	}
	return nil
}

func main() {
	bytes, err := os.ReadFile("days/day12/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	rooms := make(map[byte]Room)

	for _, r := range strings.Split(string(bytes), "\n\n\n") {
		parts := strings.Split(r, "\n\n")
		name := parts[0][6]
		template := [][]byte{}
		for _, row := range strings.Split(parts[1], "\n") {
			template = append(template, []byte(row))
		}
		mundane := [][]byte{}
		for _, row := range strings.Split(parts[2], "\n") {
			mundane = append(mundane, []byte(row))
		}
		rooms[name] = newRoom(template, mundane)
	}
	for k, v := range rooms {
		log.Print(string(k), v.routes)
	}
}
