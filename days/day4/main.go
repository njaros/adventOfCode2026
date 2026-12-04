package main

import (
	"log"
	"os"
	"strings"
)

func countInstructions(barcode string) int {
	trimed := strings.Trim(barcode, "?")
	if len(trimed) <= 1 {
		return 1
	} else {
		for mod := 1; mod < len(trimed) + 1; mod++ {
			sequence := make([]rune, mod)
			goodSequence := true
			for i, b := range trimed {
				if b != '?' {
					if sequence[i % mod] == 0 {
						sequence[i % mod] = b
					} else if sequence[i % mod] != b {
						goodSequence = false
						break
					}
				}
			}
			if goodSequence {
				return mod
			}
		}
	}
	return 0
}

func main() {
	bytes, err := os.ReadFile("./days/day4/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	countP1 := 0
	inputAsStr := string(bytes)
	barcodesP1 := strings.Split(inputAsStr, "\n")
	longBarcodeP2 := strings.ReplaceAll(inputAsStr, "\n", "")
	for _, barcode := range barcodesP1 {
		countP1 += countInstructions(barcode)
	}

	log.Printf("part 1: %d\n", countP1)
	log.Printf("part 2: %d\n", countInstructions(longBarcodeP2))
}