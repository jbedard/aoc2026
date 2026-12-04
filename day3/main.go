package main

import (
	_ "embed"
	"fmt"

	"github.com/jbedard/aoc2026/lib"
)

//go:embed input.txt
var content string

func main() {
	fmt.Printf("Boxes: %v\n", part1())
}

func part1() int {
	g := lib.NewGrid(content)

	squareCount := 0

	for r := 0; r < g.Height(); r++ {
		for c := 0; c < g.Width(); c++ {
			v := g.At(r, c)

			if v == '#' {
				for w := 1; r+w < g.Height() && c+w < g.Width(); w++ {
					if g.At(r, c+w) == v && g.At(r+w, c) == v && g.At(r+w, c+w) == v {
						squareCount++
					}
				}
			}
		}
	}

	return squareCount
}
