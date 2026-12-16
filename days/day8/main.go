package main

import (
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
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

	instructions := strings.Split(string(bytes), "\n")
	aaa1 := strings.Split(instructions[0], " ")
	aaa2 := strings.Split(instructions[1], " ")
	aaa3 := strings.Split(instructions[2], " ")
	passwd := []byte(aaa1[1])
	passStart, _ := strconv.Atoi(aaa2[2])
	passLength, _ := strconv.Atoi(aaa3[2])

	for len(passwd) < passStart + passLength {
		passwd = append(passwd, passwd[l:2*l + 1]...)
		slices.Reverse(passwd[len(passwd) - l - 1:])
		l++
	}
	log.Print("P1 = ", string(passwd[passStart - 1 : passStart + passLength - 1]))

	// Init for P2

	passStart += 100000000000000
	passwd = []byte(aaa1[1])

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
