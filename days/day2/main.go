package main

import (
	"fmt"
	"log"
	"os"
)

func colorToInt(c byte) (int, error) {
	switch c {
	case 'r': return 0, nil
	case 'o': return 1, nil
	case 'y': return 2, nil
	case 'g': return 3, nil
	case 'b': return 4, nil
	case 'v': return 5, nil
	default: return 0, fmt.Errorf("Expected byte one of 'r', 'o', 'y', 'g', 'b', 'v', have: %b", c)
	}
}

func main() {
	bytes, err := os.ReadFile("./days/day2/input.txt");
	if err != nil {
		log.Fatal(err)
	}

	census := []int{0, -1, -1, -1, -1, -1}

	current := 0
	total := 0
	for idx, b := range(bytes) {
		if i, err := colorToInt(b); err != nil {
			log.Fatalf("error during parsing command at index %d: %s", idx, err)
		} else {
			if current > i {
				total += 6 + i - current
			} else if current < i {
				total += i - current
			} else {
				total += 6
			}
			current = i
			census[i] += 1
		}
	}
	log.Printf("result part 1 = %d\n", total)
	sumP2 := 25
	for _, c := range census {
		sumP2 += c * 6
	}
	log.Printf("result part 2 = %d\n", sumP2)
}