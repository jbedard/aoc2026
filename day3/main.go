package main

import (
	_ "embed"
	"fmt"

	"github.com/jbedard/aoc2026/lib"
)

//go:embed input.txt
var content string

func main() {
	fmt.Printf("Boxes: %v\n", part1(content))
	fmt.Printf("Rotated Boxes: %v\n", part2(content))
}

func part1(content string) int {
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

func part2(content string) int {
	g := lib.NewGrid(content)

	squareCounts := map[string]int{}

	for y := 0; y < g.Height(); y++ {
		for x := 0; x < g.Width(); x++ {
			v := g.At(y, x)

			if v == '#' {
				for w := 1; w <= g.Height() && w <= g.Width(); w++ {
					for dr := 0; dr < w; dr++ {
						trY := y + dr
						trX := x + w - dr
						brY := trY + w - dr
						brX := trX - dr
						blY := brY - dr
						blX := brX - w + dr

						if blY < 0 || blX < 0 || trY >= g.Height() || trX >= g.Width() || brY >= g.Height() || brX >= g.Width() || blY >= g.Height() {
							continue
						}

						if g.At(trY, trX) == v && g.At(brY, brX) == v && g.At(blY, blX) == v {
							squareCounts[fmt.Sprintf("%d,%d,%d,%d", y, x, w, dr)]++
						}
					}
				}
			}
		}
	}

	return len(squareCounts)
}
