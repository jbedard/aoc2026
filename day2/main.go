package main

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/jbedard/aoc2026/lib"
)

//go:embed input.txt
var content string

var steps = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func main() {
	fmt.Printf("%d\n", part1())
	fmt.Printf("%d\n", part2())
}

func part1() int {
	r := 0
	curSteps := steps

	for toFindS := range lib.ReadChars(content) {
		toFind := rune(toFindS[0])
		i := slices.Index(curSteps, toFind)
		if i <= 0 {
			r += len(curSteps)
			curSteps = steps
			i = slices.Index(curSteps, toFind)
		}

		r += i
		curSteps = curSteps[i:]
	}
	return r
}

func part2() int {
	r := 0

	stepCounts := make(map[rune]int, len(steps))
	stepsTotal := 0
	for toFindS := range lib.ReadChars(content) {
		toFind := rune(toFindS[0])
		stepCounts[toFind]++
		stepsTotal++
	}

	for i := 0; i < stepsTotal; i++ {
		for j := len(steps); j > 0; j-- {
			s := (r + j) % len(steps)

			if stepCounts[steps[s]] > 0 {
				stepCounts[steps[s]]--
				fmt.Printf("%c", steps[s])
				r += j
				break
			}
		}
	}

	fmt.Println()

	return r
}
