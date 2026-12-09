package main

import (
	"log"
	"os"
	"slices"
	"strings"
)

const (
	UP = 1
	DOWN = 2
	LEFT = 4
	RIGHT = 8
	INIT = 15
	PIPE = 1
	TIRET = 2
	SEVEN = 4
	L = 8
	J = 16
	F = 32
	TILEINIT = 63
)

func possiblesToByte(p int) byte {
	if p & UP == UP {
		switch p ^ UP {
		case DOWN: return '|'
		case LEFT: return 'J'
		case RIGHT: return 'L'
		}
	}
	if p & DOWN == DOWN {
		switch p ^ DOWN {
		case LEFT: return '7'
		case RIGHT: return 'F'
		}
	}
	return '-'
}

func find(grid *[][]byte, x int, y int) byte {
	g := *grid
	possibles := INIT
	count := 4
	if x == 0 || slices.Contains([]byte{'|', 'J', '7', '#'}, g[y][x - 1]) {
		possibles ^= LEFT
		count--
	}
	if x == len(g[0]) - 1 || slices.Contains([]byte{'|', 'F', 'L', '#'}, g[y][x + 1]) {
		possibles ^= RIGHT
		count--
	}
	if y == 0 || slices.Contains([]byte{'-', 'L', 'J', '#'}, g[y - 1][x]) {
		possibles ^= UP
		count--
	}
	if y == len(g) - 1 || slices.Contains([]byte{'-', 'F', '7', '#'}, g[y + 1][x]) {
		possibles ^= DOWN
		count--
	}
	if count == 2 {
		return possiblesToByte(possibles)
	}
	count = 0
	mustConnect := 0
	if x > 0 && slices.Contains([]byte{'F', '-', 'L'}, g[y][x - 1]) {
		mustConnect |= LEFT
		count++
	}
	if x < len(g[0]) - 1 && slices.Contains([]byte{'J', '7', '-'}, g[y][x + 1]) {
		mustConnect |= RIGHT
		count++
	}
	if y > 0 && slices.Contains([]byte{'|', '7', 'F'}, g[y - 1][x]) {
		mustConnect |= UP
		count++
	}
	if y < len(g) - 1 && slices.Contains([]byte{'|', 'J', 'L'}, g[y + 1][x]) {
		mustConnect |= DOWN
		count++
	}
	if count == 2 {
		return possiblesToByte(mustConnect)
	}
	return '.'
}

func calcTime(g [][]byte) int {
	height := len(g)
	width := len(g[0])
	count := 0
	for y := range height {
		for x := range width {
			b := g[y][x]
			mult := 0
			switch b {
			case '|': mult = 2
			case '-': mult = 3
			case 'F': mult = 5
			case '7': mult = 7
			case 'L': mult = 11
			case 'J': mult = 13
			}
			count += mult * (1 + y + 1000 * x)
		}
	}
	return count
}

func guessDfsP2(grid *[][]byte, totalPlaced int, toPlace int, pt [2]int, from [2]int, found *bool, screenShot *[][]byte) {
	g := *grid
	possibles := TILEINIT
	height := len(g)
	width := len(g[0])
	if from[0] < pt[0] {
		if pt[0] < width - 1 {
			if slices.Contains([]byte{'7', 'J', '-'}, g[pt[1]][pt[0] + 1]) {
				g[pt[1]][pt[0]] = '-'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', 'L', '|', 'F'}, g[pt[1]][pt[0] + 1]) {
				possibles ^= '-'
			}
		} else {
			possibles ^= '-'
		}
		if pt[1] > 0 {
			if slices.Contains([]byte{'7', 'F', '|'}, g[pt[1] - 1][pt[0]]) {
				g[pt[1]][pt[0]] = 'J'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', 'L', '-', 'J'}, g[pt[1] - 1][pt[0]]) {
				possibles ^= 'J'
			}
		} else {
			possibles ^= 'J'
		}
		if pt[1] < height - 1 {
			if slices.Contains([]byte{'L', 'J', '|'}, g[pt[1] + 1][pt[0]]) {
				g[pt[1]][pt[0]] = '7'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', '7', '-', 'F'}, g[pt[1] + 1][pt[0]]) {
				possibles ^= '7'
			}
		} else {
			possibles ^= '7'
		}
		possibles ^= (PIPE | L | F)
	} else if pt[0] < from[0] {
		if pt[0] > 0 {
			if slices.Contains([]byte{'F', 'L', '-'}, g[pt[1]][pt[0] - 1]) {
				g[pt[1]][pt[0]] = '-'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', '7', '|', 'J'}, g[pt[1]][pt[0] - 1]) {
				possibles ^= '-'
			}
		} else {
			possibles ^= '-'
		}
		if pt[1] > 0 {
			if slices.Contains([]byte{'7', 'F', '|'}, g[pt[1] - 1][pt[0]]) {
				g[pt[1]][pt[0]] = 'L'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', 'L', '-', 'J'}, g[pt[1] + 1][pt[0]]) {
				possibles ^= 'L'
			}
		} else {
			possibles ^= 'L'
		}
		if pt[1] < height - 1 {
			if slices.Contains([]byte{'L', 'J', '|'}, g[pt[1] + 1][pt[0]]) {
				g[pt[1]][pt[0]] = 'F'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', '7', '-', 'F'}, g[pt[1] + 1][pt[0]]) {
				possibles ^= 'F'
			}
		} else {
			possibles ^= 'F'
		}
		possibles ^= (PIPE | SEVEN | J)
	} else if from[1] < pt[1] {
		if pt[0] < width - 1 {
			if slices.Contains([]byte{'7', 'J', '-'}, g[pt[1]][pt[0] + 1]) {
				g[pt[1]][pt[0]] = 'L'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', 'L', '|', 'F'}, g[pt[1]][pt[0] + 1]) {
				possibles ^= 'L'
			}
		} else {
			possibles ^= 'L'
		}
		if pt[0] > 0 {
			if slices.Contains([]byte{'F', 'L', '-'}, g[pt[1]][pt[0] - 1]) {
				g[pt[1]][pt[0]] = 'J'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', '7', '|', 'J'}, g[pt[1]][pt[0] - 1]) {
				possibles ^= 'J'
			}
		} else {
			possibles ^= 'J'
		}
		if pt[1] < height - 1 {
			if slices.Contains([]byte{'L', 'J', '|'}, g[pt[1] + 1][pt[0]]) {
				g[pt[1]][pt[0]] = '|'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', '7', '-', 'F'}, g[pt[1] + 1][pt[0]]) {
				possibles ^= '|'
			}
		} else {
			possibles ^= '|'
		}
		possibles ^= (TIRET | SEVEN | F)
	} else {
		if pt[0] < width - 1 {
			if slices.Contains([]byte{'7', 'J', '-'}, g[pt[1]][pt[0] + 1]) {
				g[pt[1]][pt[0]] = 'F'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', 'L', '|', 'F'}, g[pt[1]][pt[0] + 1]) {
				possibles ^= 'F'
			}
		} else {
			possibles ^= 'F'
		}
		if pt[0] > 0 {
			if slices.Contains([]byte{'F', 'L', '-'}, g[pt[1]][pt[0] - 1]) {
				g[pt[1]][pt[0]] = '7'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', '7', '|', 'J'}, g[pt[1]][pt[0] - 1]) {
				possibles ^= '7'
			}
		} else {
			possibles ^= '7'
		}
		if pt[1] > 0 {
			if slices.Contains([]byte{'7', 'F', '|'}, g[pt[1] - 1][pt[0]]) {
				g[pt[1]][pt[0]] = '|'
				dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
				g[pt[1]][pt[0]] = '.'
				return
			}
			if slices.Contains([]byte{'#', 'J', '-', 'L'}, g[pt[1] - 1][pt[0]]) {
				possibles ^= '|'
			}
		} else {
			possibles ^= '|'
		}
		possibles ^= (TIRET | L | J)
	}

	if possibles & TIRET == TIRET {
		g[pt[1]][pt[0]] = '-'
		if from[0] < pt[0] {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		} else {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		}
	}
	if possibles & PIPE == PIPE {
		g[pt[1]][pt[0]] = '|'
		if from[1] < pt[1] {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] + 1}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		} else {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		}
	}
	if possibles & SEVEN == SEVEN {
		g[pt[1]][pt[0]] = '7'
		if from[0] < pt[0] {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] + 1}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		} else {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		}
	}
	if possibles & L == L {
		g[pt[1]][pt[0]] = 'L'
		if from[0] > pt[0] {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		} else {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		}
	}
	if possibles & F == F {
		g[pt[1]][pt[0]] = 'F'
		if from[0] > pt[0] {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] + 1}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		} else {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		}
	}
	if possibles & J == J {
		g[pt[1]][pt[0]] = 'J'
		if from[0] < pt[0] {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		} else {
			dfsP2(grid, totalPlaced + 1, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
			g[pt[1]][pt[0]] = '.'
		}
	}
}

func dfsP2(grid *[][]byte, totalPlaced int, toPlace int, pt [2]int, from [2]int, found *bool, screenShot *[][]byte) {
	if *found == true {
		return
	}
	if totalPlaced == toPlace {
		*found = true
		*screenShot = *grid
		return
	}
	g := *grid
	switch g[pt[1]][pt[0]] {
	case '-': {
		if from[0] < pt[0] {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
		} else {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
		}
	}
	case '|': {
		if from[1] < pt[1] {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0], pt[1] + 1}, pt, found, screenShot)
		} else {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
		}
	}
	case 'F': {
		if from[1] > pt[1] {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
		} else {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0], pt[1] + 1}, pt, found, screenShot)
		}
	}
	case 'J': {
		if from[1] < pt[1] {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
		} else {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
		}
	}
	case '7': {
		if from[1] > pt[1] {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0] - 1, pt[1]}, pt, found, screenShot)
		} else {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0], pt[1] + 1}, pt, found, screenShot)
		}
	}
	case 'L': {
		if from[1] < pt[1] {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0] + 1, pt[1]}, pt, found, screenShot)
		} else {
			dfsP2(grid, totalPlaced, toPlace, [2]int{pt[0], pt[1] - 1}, pt, found, screenShot)
		}
	}
	case '.': {
		guessDfsP2(grid, totalPlaced, toPlace, pt, from, found, screenShot)
	}
	}
}

func main() {
	bytes, err := os.ReadFile("days/day9/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	lines := strings.Split(string(bytes), "\n")
	width := len(lines[0])
	height := len(lines)
	grid := make([][]byte, 0, height)

	for _, line := range lines {
		row := make([]byte, 0, width)
		for _, b := range []byte(line) {
			row = append(row, b)
		}
		grid = append(grid, row)
	}

	count := -1
	for count != 0 {
		count = 0
		for y := range height {
			for x := range width {
				if grid[y][x] == '.' {
					onlyChoice := find(&grid, x, y)
					if onlyChoice != '.' {
						count += 1
						grid[y][x] = onlyChoice
					} 
				}
			}
		}
	}

	log.Printf("P1 = %d", calcTime(grid))

	goal := 0
	for y := range height {
		for x := range width {
			if grid[y][x] == '.' {
				goal += 1
			}
		}
	}

	found := false
	screenshot := [][]byte{}
	dfsP2(&grid, 0, goal, [2]int{0, 0}, [2]int{1, 0}, &found, &screenshot)

	log.Printf("P2 = %d", calcTime(screenshot))
}
