package main

import (
	"log"
	"os"
	"strconv"
	"strings"
)

const (
	BKSP = 0
	OCT = 1
	REPLACE = 2
	APPEND = 3
	DIV = 4
	MUL = 5
)

type button struct {
	val int
	new int
	op int
}

func newButton(val int, new int, op int) button {
	return button{val, new, op}
}

func buttonFromBytes(val byte, new byte, op int) button {
	return button{
		val: int(val - '0'),
		new: int(new - '0'),
		op: op,
	}
}

func buttonFromStr(str string) button {
	switch len(str) {
	case 3: return buttonFromBytes(str[1], 0, APPEND)
	case 4:
		if str[1] == '*' {
			return buttonFromBytes(str[2], 0, MUL)
		} else {
			return buttonFromBytes(str[2], 0, DIV)
		}
	case 5: return buttonFromBytes(0, 0, OCT)
	case 6:
		if str[1] == 'b' {
			return buttonFromBytes(0, 0, BKSP)
		} else {
			return buttonFromBytes(str[1], str[4], REPLACE)
		}
	default: return newButton(0, 0, 0)
	}
}

func bksp(n int) int {
	return n / 10
}

func oct(n int) int {
	if n < 8 {
		return n
	}
	return 10 * oct(n / 8) + n % 8
}

func replace(n int, old int, new int) int {
	strN := strconv.Itoa(n)
	strOld := strconv.Itoa(old)
	strNew := strconv.Itoa(new)
	replaced, _ := strconv.Atoi(strings.ReplaceAll(strN, strOld, strNew))
	return replaced
}

func app(n int, toAppend int) int {
	return n * 10 + toAppend
}

func (b button) doop(n int) int {
	switch b.op {
	case BKSP: return bksp(n)
	case OCT: return oct(n)
	case REPLACE: return replace(n, b.val, b.new)
	case APPEND: return app(n, b.val)
	case DIV: return n / b.val
	case MUL: return n * b.val
	default: log.Fatal("Unknown op")
	}
	return 0
}

func dfs(buttons *[]button, screen int, depth int, maxDepth int, numberCounter *map[int]bool) {
	(*numberCounter)[screen] = true
	if depth < maxDepth {	
		for _, btn := range *buttons {
			dfs(buttons, btn.doop(screen), depth + 1, maxDepth, numberCounter)
		}
	}
}

func dfsP2(buttons *[]button, screen int, numberCounter *map[int]bool) {
	if _, ok := (*numberCounter)[screen]; ok == true {
		return
	}
	if screen >= 10000 {
		return
	}
	(*numberCounter)[screen] = true
	for _, btn := range *buttons {
		dfsP2(buttons, btn.doop(screen), numberCounter)
	}
}

func main() {
	bytes, err := os.ReadFile("./days/day5/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	buttons := make([]button, 0, 10)

	for _, btnAsStr := range strings.Split(string(bytes), " ") {
		buttons = append(buttons, buttonFromStr(btnAsStr))
	}

	maxDepth := 3
	counterP1 := make(map[int]bool)
	counterP2 := make(map[int]bool)

	dfs(&buttons, 0, 0, maxDepth, &counterP1)
	resP1 := 0
	for k := range counterP1 {
		resP1 += k
	}

	dfsP2(&buttons, 0, &counterP2)
	resP2 := 0
	for k := range counterP2 {
		resP2 += k
	}
	log.Printf("P1: %d\n", resP1)
	log.Printf("P2: %d\n", resP2)
}