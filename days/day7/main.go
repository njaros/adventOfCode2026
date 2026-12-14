package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	AT = 0
	FROM = 1
	BETWEEN = 2
	SYM = 3
)

type point struct {
	x int
	y int
}

type op struct {
	kind int
	vec point
	a string
	b string
}

type node struct {
	name string
	cached bool
	cache point
	ops []op
}

func newOp(kind int, v string, a string, b string, inv bool) op {
	strVec := strings.Split(v, ",")
	x, _ := strconv.Atoi(strVec[0])
	y, _ := strconv.Atoi(strVec[1])
	pt := point{x, y}
	if inv {
		pt = pt.mul(-1)
	}
	return op{kind, pt, a, b}
}

func newNode(name string) *node {
	return &node{name, false, point{0, 0}, []op{}}
}

func (n *node) addOp(kind int, v string, a string, b string, inv bool) {
	if kind == AT {
		strVec := strings.Split(v, ",")
		x, _ := strconv.Atoi(strVec[0])
		y, _ := strconv.Atoi(strVec[1])
		n.cached = true
		n.cache = point{x, y}
	} else {
		n.ops = append(n.ops, newOp(kind, v, a, b, inv))
	}
}

func (p *point) addValue(o point) {
	p.x += o.x
	p.y += o.y
}

func (p point) add(o point) point {
	return point {
		p.x + o.x,
		p.y + o.y,
	}
}

func (p point) sub(o point) point {
	return point {
		p.x - o.x,
		p.y - o.y,
	}
}

func (p point) divide(n int) point {
	return point{
		p.x / n,
		p.y / n,
	}
}

func (p point) mul(n int) point {
	return point{
		p.x * n,
		p.y * n,
	}
}

func kindToStr(kind int) string {
	switch kind {
	case FROM: return "from"
	case BETWEEN: return "between"
	case SYM: return "sym"
	}
	return "unknown"
}

func (n *node) PrintOps() {
	for _, op := range n.ops {
		fmt.Printf("\n        %s %s | %s", kindToStr(op.kind), op.a, op.b)
	}
}

func (o op) doop(registry *map[string]*node, from map[string]bool) (point, bool) {
	reg := *registry
	var pt point
	a, ok := reg[o.a]
	if !ok {
		log.Fatalf("o.a: %s not found", o.a)
	}
	resA, ok := a.doop(registry, from)
	if !ok {
		return pt, false
	}
	switch o.kind {
	case FROM: {
		pt = o.vec.add(resA)
	}
	case BETWEEN: {
		b, ok := reg[o.b]
		if !ok {
			log.Fatalf("o.b: %s not found", o.b)
		}
		resB, ok := b.doop(registry, from)
		if !ok {
			return pt, false
		}
		pt = resA.add(resB).divide(2)
	}
	case SYM: {
		b, ok := reg[o.b]
		if !ok {
			log.Fatalf("o.b: %s not found", o.b)
		}
		resB, ok := b.doop(registry, from)
		if !ok {
			return pt, false
		}

		pt = resA.mul(2).sub(resB)
		// log.Printf("%s: %v, %s: %v, pt: %v", a.name, resA, b.name, resB, pt)
	}
	default: log.Fatalf("unknown doop command")
	}
	return pt, true
}

func (n *node) doop(registry *map[string]*node, from map[string]bool) (point, bool) {
	var pt point
	fmt.Printf("\n%s = ", n.name)
	resolved := false
	from[n.name] = true
	if n.cached {
		fmt.Println(n.cache)
		return n.cache, true
	}
	n.PrintOps()
	from[n.name] = true
	for _, ope := range n.ops {
		if _, findA := from[ope.a]; !findA || (*registry)[ope.a].cached {
			if _, findB := from[ope.b]; !findB || (*registry)[ope.b].cached {
				pt, resolved = ope.doop(registry, from)
				if resolved {
					break
				}
			}
		}
	}
	if resolved {
		n.cached = true
		n.cache = pt
	}
	return pt, resolved
}

func getOrCreateNode(name string, registry *map[string]*node) *node {
	n, ok := (*registry)[name]
	if !ok {
		n = newNode(name)
		(*registry)[name] = n
	}
	return n
}

func (n *node) resolveFromLeaves(registry *map[string]*node) {
	reg := *registry
	collect := map[string]bool{}
	for _, ope := range n.ops {
		if reg[ope.a].cached == false {
			collect[ope.a] = true
		}
		if ope.kind != FROM && reg[ope.b].cached == false {
			collect[ope.b] = true
		}
	}
	for k := range collect {
		n := (*registry)[k]
		for _, ope := range n.ops {
			if reg[ope.a].cached {
				if ope.kind == FROM || reg[ope.b].cached {
					pt, _ := ope.doop(registry, map[string]bool{})
					n.cached = true
					n.cache = pt
				}
			}
		}
	}
}

func resolveFromLeaves(registry *map[string]*node) {
	for {
		count := 0
		for _, v := range (*registry) {
			if v.cached {
				count += 1
				v.resolveFromLeaves(registry)
			}
		}
		log.Print(count)
		if count == 322 {
			return
		}
	}
}

func (n *node) Merge(o *node) {
	if o.cached {
		n.cached = true
		n.cache = o.cache
	}
	for _, op := range o.ops {
		if !slices.Contains(n.ops, op) {
			n.ops = append(n.ops, op)
		}
	}
}

func replaceAllName(registry *map[string]*node, from, to string) {
	delete(*registry, from)
	for _, v := range *registry {
		for i := 0; i < len(v.ops); i++ {
			if v.ops[i].a == from {
				v.ops[i].a = to
			}
			if v.ops[i].b == from {
				v.ops[i].b = to
			}
		}
	}
}

func mergeIdenticalsWithFrom(registry *map[string]*node) {
	reg := *registry
	for _, v := range reg {
		toMerge := make(map[string]string)
		for i := 0; i < len(v.ops) - 1; i++ {
			if v.ops[i].kind == FROM {
				for j := i + 1; j < len(v.ops); j++ {
					if v.ops[j].kind == FROM {
						if v.ops[i].vec == v.ops[j].vec {
							toMerge[v.ops[i].a] = v.ops[j].a
							break
						}
					}
				}
			}
		}
		for key, val := range toMerge {
			if key != val {
				reg[key].Merge(reg[val])
				replaceAllName(registry, val, key)
				removeDouble(registry)
			}
		}
	}
}

func removeDouble(registry *map[string]*node) {
	for _, v := range *registry {
		idxToRemove := map[int]bool{}
		for i := 0; i < len(v.ops) - 1; i++ {
			for j := i + 1; j < len(v.ops); j++ {
				if v.ops[i] == v.ops[j] {
					idxToRemove[j] = true
				} else if v.ops[i].kind == BETWEEN && v.ops[j].kind == BETWEEN && v.ops[i].a == v.ops[j].b && v.ops[i].b == v.ops[j].a  {
					idxToRemove[j] = true
				}
			}
		}
		sortedIdx := slices.Collect(maps.Keys(idxToRemove))
		slices.Sort(sortedIdx)
		slices.Reverse(sortedIdx)
		for _, idx := range sortedIdx {
			v.ops = append(v.ops[:idx], v.ops[idx + 1:]...)
		}
	}
}

func mergeIdenticalsWithSym(registry *map[string]*node) {
	reg := *registry
	for _, v := range reg {
		toMerge := make(map[string]string)
		for i := 0; i < len(v.ops) - 1; i++ {
			if v.ops[i].kind == SYM {
				for j := i + 1; j < len(v.ops); j++ {
					if v.ops[j].kind == SYM {
						if v.ops[i].a == v.ops[j].a {
							toMerge[v.ops[i].b] = v.ops[j].b
							break
						}
						if v.ops[i].b == v.ops[j].b {
							toMerge[v.ops[i].a] = v.ops[j].a
							break
						}
					}
				}
			}
		}
		for key, val := range toMerge {
			if key != val {
				reg[key].Merge(reg[val])
				replaceAllName(registry, val, key)
				removeDouble(registry)
			}
		}
	}
}

func mergeIdenticalsWithBetween(registry *map[string]*node) {
	reg := *registry
	for _, v := range reg {
		toMerge := make(map[string]string)
		for i := 0; i < len(v.ops) - 1; i++ {
			if v.ops[i].kind == BETWEEN {
				for j := i + 1; j < len(v.ops); j++ {
					if v.ops[j].kind == BETWEEN {
						if v.ops[i].a == v.ops[j].a {
							toMerge[v.ops[i].b] = v.ops[j].b
						break
						}
						if v.ops[i].b == v.ops[j].b {
							toMerge[v.ops[i].a] = v.ops[j].a
							break
						}
						if v.ops[i].a == v.ops[j].b {
							toMerge[v.ops[i].b] = v.ops[j].a
							break
						}
						if v.ops[i].b == v.ops[j].a {
							toMerge[v.ops[i].a] = v.ops[j].b
							break
						}
					}
				}
			}
		}
		for key, val := range toMerge {
			if key != val {
				reg[key].Merge(reg[val])
				replaceAllName(registry, val, key)
				removeDouble(registry)
			}
		}
	}
}

func main() {
	bytes, err := os.ReadFile("days/day7/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	registry := make(map[string]*node)
	for _, line := range strings.Split(string(bytes), "\n") {
		words := strings.Split(line, " ")
		switch words[2] {
		case "at": {
			getOrCreateNode(words[0], &registry).addOp(AT, words[3], "", "", false)
		}
		case "between": {
			getOrCreateNode(words[0], &registry).addOp(BETWEEN, "0,0", words[3], words[5], false)
			getOrCreateNode(words[3], &registry).addOp(SYM, "0,0", words[0], words[5], false)
			getOrCreateNode(words[5], &registry).addOp(SYM, "0,0", words[0], words[3], false)
		}
		default: {
			getOrCreateNode(words[0], &registry).addOp(FROM, words[2], words[4], "", false)
			getOrCreateNode(words[4], &registry).addOp(FROM, words[2], words[0], "", true)
		}
		}
	}
	log.Print(len(registry))
	mergeIdenticalsWithFrom(&registry)
	mergeIdenticalsWithBetween(&registry)
	mergeIdenticalsWithSym(&registry)
	log.Print(len(registry))

	shovel, ok := registry["SHOVEL"]
	if !ok {
		log.Fatal("SHOVEL not found")
	}
	resP1, _ := shovel.doop(&registry, map[string]bool{})
	log.Printf("P1: %d,%d", resP1.x, resP1.y)
	log.Print("P1 must be 17123,16607")

	registry["X"].Merge(registry["FFFW"])
	replaceAllName(&registry, "FFFW", "X")
	removeDouble(&registry)
	X, ok := registry["X"]
	if !ok {
		log.Fatal("X not found")
	}
	resolveFromLeaves(&registry)
	var resP2 point
	// xFound := false
	// for xFound == false {
	// 	for k, v := range registry {
	// 		resP2, ok = v.doop(&registry, map[string]bool{})
	// 		if ok {
	// 			if k == "X" {
	// 				xFound = true
	// 			}
	// 		}
	// 	}
	// }
	resP2, ok = X.doop(&registry, map[string]bool{})
	log.Printf("P2: %d,%d", resP2.x, resP2.y)
	log.Print("not 102,41")
}
