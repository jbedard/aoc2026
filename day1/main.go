package main

import (
	_ "embed"
	"fmt"

	"github.com/jbedard/aoc2026/lib"
)

//go:embed input.txt
var content string

func main() {
	counts := map[int]int{}
	for line := range lib.ReadLines(content) {
		var num int
		fmt.Sscanf(line, "%d", &num)
		counts[num]++
	}

	max := 0
	rcounts := map[int][]int{}
	for num, count := range counts {
		if count > max {
			max = count
		}
		rcounts[count] = append(rcounts[count], num)
	}

	maxes := []int{}
	for {
		nums, exists := rcounts[max]
		if exists {
			for _, n := range nums {
				maxes = append(maxes, n)
				if len(maxes) == 3 {
					break
				}
			}
		}
		max--
		if len(maxes) == 3 || max == 0 {
			break
		}
	}

	min := 0
	mins := []int{}
	for {
		nums, exists := rcounts[min]
		if exists {
			for _, n := range nums {
				mins = append(mins, n)
				if len(mins) == 3 {
					break
				}
			}
		}
		min++
		if len(mins) == 3 || min == max {
			break
		}
	}

	fmt.Printf("%v\n\nmaxes: %v: %v\nmins: %v: %v\n", rcounts, maxes, maxes[0]*maxes[1]*maxes[2], mins, mins[0]*mins[1]*mins[2])
}
