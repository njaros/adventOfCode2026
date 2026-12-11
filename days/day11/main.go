package main

import (
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	None = 0
	Less = 1
	More = 2
)

const (
	Add = 0
	Sub = 1
)

type IfStatement struct {
	kind int
	than int
}

func (i IfStatement) Check(acc int) bool {
	switch i.kind {
	case None: return true
	case Less: return acc < i.than
	}
	return acc > i.than
}

type Value struct {
	self bool
	immediate int
}

func (v Value) Get(acc int) int {
	if v.self {
		return acc
	}
	return v.immediate
}

type Operand int

func (op Operand) doop(acc int, a, b Value) int {
	if op == Add {
		return a.Get(acc) + b.Get(acc)
	}
	return a.Get(acc) - b.Get(acc)
}

func (op Operand) doReverse(prev int, a, b Value) int {
	if op == Add {
		if a.self {
			return prev - b.immediate
		}
		return prev - a.immediate
	}
	return a.immediate - prev
}

type Instruction struct {
	ifStatement IfStatement
	op Operand
	a Value
	b Value
}

func (i Instruction) Next(acc int) int {
	if i.ifStatement.Check(acc) {
		return i.op.doop(acc, i.a, i.b)
	}
	return acc
}

func (i Instruction) Previous(prevs map[int]bool) map[int]bool {
	possibles := make(map[int]bool, len(prevs))
	for p := range prevs {
		rev := i.op.doReverse(p, i.a, i.b)
		if i.ifStatement.Check(rev) {
			possibles[rev] = true
		}
		if i.ifStatement.Check(p) == false {
			possibles[p] = true
		}
	}
	return possibles
}

func parseValue(s string) Value {
	if s == "acc" {
		return Value{true, 0}
	}
	n, _ := strconv.Atoi(s)
	return Value{false, n}
}

func parseOp(s string) Operand {
	if s == "+" {
		return Operand(Add)
	}
	return Operand(Sub)
}

func parseIf(s string) IfStatement {
	terms := strings.Split(s, " ")
	cmp := Less
	if terms[1] == ">" {
		cmp = More
	}
	n, _ := strconv.Atoi(terms[2])
	return IfStatement{cmp, n}
}

func main() {
	bytes, err := os.ReadFile("days/day11/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	instructions := make([]Instruction, 0)

	for _, instr := range strings.Split(string(bytes), "\n") {
		var i Instruction
		instr = instr[6:]
		opAndIf := strings.Split(instr, " if ")
		if len(opAndIf) == 2 {
			i.ifStatement = parseIf(opAndIf[1])
		} else {
			i.ifStatement = IfStatement{None, 0}
		}
		opTerms := strings.Split(opAndIf[0], " ")
		i.a = parseValue(opTerms[0])
		i.b = parseValue(opTerms[2])
		i.op = parseOp(opTerms[1])
		instructions = append(instructions, i)
	}

	acc := 2026
	for _, instr := range instructions {
		acc = instr.Next(acc)
	}

	log.Print("P1 = ", acc)

	slices.Reverse(instructions)

	possibilities := map[int]bool{}
	possibilities[2026] = true
	for idx, instr := range instructions {
		log.Printf("%d / %d", idx, len(instructions))
		possibilities = instr.Previous(possibilities)
		log.Print(len(possibilities))
	}
	log.Print("P2 = ", len(possibilities))
}
