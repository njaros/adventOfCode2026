package main

import (
	"fmt"
	"log"
	"os"
	"slices"
)

func getIterNeed(startLen, passLen, seedLen int) int {
	n := 0
	for n * (n + 1) <= 2 * (startLen + passLen - seedLen) {
		n += 1
	}
	return n
}

func passLenAfterN(seedLen, n int) int {
	return (n * (n + 1)) / 2 + seedLen
}

func main() {
	bytes, err := os.ReadFile("days/day8/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	l := 0

	var aaa1 string
	var passStart, passLength int
	acc, err := fmt.Sscanf(string(bytes), "Seed: %s\nPassword start: %d\nPassword length: %d", &aaa1, &passStart, &passLength)
	if err != nil {
		log.Fatalf("at parsing %d, err: %s", acc, err.Error())
	}
	passwd := []byte(aaa1)

	for len(passwd) < passStart + passLength {
		passwd = append(passwd, passwd[l:2*l + 1]...)
		slices.Reverse(passwd[len(passwd) - l - 1:])
		l++
	}
	log.Print("P1 = ", string(passwd[passStart - 1 : passStart + passLength - 1]))

	// Init for P2

	passStart += 100000000000000
	passwd = []byte(aaa1)

	// Find the nth iteration to get 10^15 len
	n := getIterNeed(passStart, passLength, len(passwd))

	// Deduce the len for the last copy need
	lenNeed := 2 * n - 1

	// Get the last copy need
	big := make([]byte, 0, 2 * n)
	big = append(big, passwd...)
	l = 0
	for len(big) < lenNeed {
		big = append(big, big[l:2*l + 1]...)
		slices.Reverse(big[len(big) - l - 1:])
		l++
	}
	startPassLastInBlock := passStart - passLenAfterN(len(passwd), n - 1)
	blockP2 := big[n:2*n]
	slices.Reverse(blockP2)
	log.Print("P2 = ", string(blockP2[startPassLastInBlock:startPassLastInBlock+passLength]))
}
