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

	fmt.Printf("%d\n", r)
}
