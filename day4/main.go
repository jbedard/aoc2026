package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/jbedard/aoc2026/lib"
)

//go:embed input.txt
var content string

func main() {
	fmt.Printf("Part1: %v\n", part1(content))
	fmt.Printf("Part2: %v\n", part2(content))
}

func findMatch(line string) string {
	// try every possible pattern length
	for rl := 1; rl <= len(line); rl++ {
		vars := make([]rune, rl)

		mismatch := false
		for i := 0; i < len(line) && !mismatch; i += rl {
			for j := 0; j < rl && i+j < len(line) && !mismatch; j++ {
				// ? in the pattern can match anything
				if line[j] == '?' && line[i+j] != '?' {
					if vars[j] == 0 {
						vars[j] = rune(line[i+j])
					} else if vars[j] != rune(line[i+j]) {
						mismatch = true
					}
				} else if line[j] != '?' && line[i+j] == '?' {
					if vars[j] == 0 {
						vars[j] = rune(line[j])
					} else if vars[j] != rune(line[j]) {
						mismatch = true
					}
				} else if line[j] != line[i+j] {
					mismatch = true
				} else if line[j] != '?' {
					vars[j] = rune(line[j])
				}
			}
		}

		if mismatch {
			continue
		}

		// Default ? to 'o' if not set
		for i := 0; i < rl; i++ {
			if vars[i] == 0 {
				vars[i] = 'o'
			}
		}

		return string(vars)
	}

	panic("no match found")
}

func part1(content string) int {
	r := 0

	for line := range lib.ReadLines(content) {
		r += len(findMatch(strings.TrimSpace(line)))
	}

	return r
}

func part2(content string) int {
	return len(findMatch(strings.ReplaceAll(content, "\n", "")))
}
