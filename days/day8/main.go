package main

import (
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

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
	log.Print(string(passwd))
	log.Print(string(passwd[passStart - 1 : passStart + passLength - 1]))

	passStart += 100000000000000
	// log.Print(passStart)
	// for len(passwd) < passStart + passLength {
	// 	log.Print(len(passwd))
	// 	passwd = append(passwd, passwd[l:2*l + 1]...)
	// 	slices.Reverse(passwd[len(passwd) - l - 1:])
	// 	l++
	// }
	// log.Print(string(passwd))
	// log.Print(string(passwd[passStart - 1 : passStart + passLength - 1]))
	log.Print(math.Sqrt(200000000000000))
}
