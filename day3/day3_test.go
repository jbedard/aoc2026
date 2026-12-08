package main

import "testing"

func TestPart1(t *testing.T) {
	got := part1(`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`)
	if got != 5 {
		t.Errorf("part1() = %v, want %v", got, 5)
	}
}

func TestPart2_00(t *testing.T) {
	got := part2(`
..#..
.....
#...#
.....
..#..
`)
	if got != 1 {
		t.Errorf("part2() = %v, want %v", got, 1)
	}
}

func TestPart2_0(t *testing.T) {
	got := part2(`
....#..
.......
#......
.......
......#
.......
..#....`)
	if got != 1 {
		t.Errorf("part2() = %v, want %v", got, 1)
	}
}

func TestPart2_1(t *testing.T) {
	got := part2(`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`)
	if got != 6 {
		t.Errorf("part2() = %v, want %v", got, 6)
	}
}

func TestPart2_2(t *testing.T) {
	got := part2(`
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`)
	if got != 6 {
		t.Errorf("part2() = %v, want %v", got, 6)
	}
}
