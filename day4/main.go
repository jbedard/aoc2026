package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/jbedard/aoc2026/lib"
)

//go:embed input.txt
var content string

var TYPES = []rune{'o', 'v', 'r', 'y', 'g', 'b'}

func main() {
	fmt.Printf("Part1: %v\n", part1(content))
}

func match(line, pattern string) bool {
	for i := 0; i < len(line); i++ {
		if line[i] == '?' {
			continue
		}

		if line[i] != pattern[i%len(pattern)] {
			return false
		}
	}
	return true
}

func findMatch(line string) string {
	return findMatch2(line, []rune{}, 0)
}

func findMatch2(line string, m []rune, i int) string {
	for ; i < len(line); i++ {
		if line[i] != '?' {
			m = append(m, rune(line[i]))

			pat := string(m)
			if match(line, pat) {
				return pat
			}
		} else {
			best := ""

			for _, p := range TYPES {
				pm := m[0:]
				pm = append(pm, p)

				if match(line, string(pm)) {
					if best == "" || len(string(pm)) < len(best) {
						best = string(pm)
						break
					}
				} else {
					if m := findMatch2(line, pm, i+1); m != "" && (best == "" || len(m) < len(best)) {
						best = m
					}
				}
			}

			return best
		}
	}
	return string(m)
}

func part1(content string) int {
	r := 0

	for line := range lib.ReadLines(content) {
		r += len(findMatch(strings.TrimSpace(line)))
	}

	return r
}
