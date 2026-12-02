package main

import (
	"cmp"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, err := os.ReadFile("./days/day1/input.txt")
	if err != nil {
		log.Fatalf("error while reading file: %s\n", err.Error())
	}

	collector := make(map[int]int)
	str := string(input)
	splitted := strings.Split(str, "\n")

	for _, elt := range(splitted) {
		if n, err := strconv.Atoi(elt); err != nil {
			log.Fatalf("error while converting string into int: %s\n", err.Error())
		} else {
			if i, ok := collector[n]; ok == false {
				collector[n] = 1
			} else {
				collector[n] = i + 1
			}
		}
	}

	len := len(collector)

	toSort := make([][2]int, 0, len)
	for key, val := range(collector) {
		toSort = append(toSort, [2]int{key, val})
	}
	slices.SortFunc(toSort, func(a [2]int, b [2]int) int {
		return -cmp.Compare(a[1], b[1])
	})

	log.Printf("part 1: %d\n", toSort[0][0] * toSort[1][0] * toSort[2][0])
	log.Printf("part 2: %d\n", toSort[len - 1][0] * toSort[len - 2][0] * toSort[len - 3][0])
}