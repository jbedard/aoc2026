package main

import "testing"

func TestFindMatch(t *testing.T) {
	if findMatch("abc") != "abc" {
		t.Errorf("expected match for 'abc' to be 'abc'")
	}
	if findMatch("abab") != "ab" {
		t.Errorf("expected match for 'abab' to be 'ab'")
	}
	if got := findMatch("a?c"); got != "aoc" {
		t.Errorf("expected match for 'a?c' to be 'aoc', got '%v'", got)
	}
	if got := findMatch("???"); got != "o" {
		t.Errorf("expected match for '???' to be 'o', got '%v'", got)
	}
	if got := findMatch("a?a"); got != "a" {
		t.Errorf("expected match for 'a?a' to be 'a', got '%v'", got)
	}
	if got := findMatch("rgbrgbrgbr"); got != "rgb" {
		t.Errorf("expected match for 'rgbrgbrgbr' to be 'rgb', got '%v'", got)
	}
	if got := findMatch("?rv"); got != "vr" {
		t.Errorf("expected match for '?rv' to be 'vr', got '%v'", got)
	}
	if got := findMatch("o??v???y"); got != "ooyvo" {
		t.Errorf("expected match for 'o??v???y' to be 'ooyvo', got '%v'", got)
	}
	if got := findMatch("??bg?v??"); got != "ovbg" {
		t.Errorf("expected match for '??bg?v??' to be 'ovbg', got '%v'", got)
	}
	if got := findMatch("??"); got != "o" {
		t.Errorf("expected match for '??' to be 'o', got '%v'", got)
	}
	if got := findMatch("??b?????"); got != "b" {
		t.Errorf("expected match for '??b?????' to be 'b', got '%v'", got)
	}
}

func TestPart1Example(t *testing.T) {
	content := `
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`
	got := part1(content)
	if got != 16 {
		t.Errorf("expected part1 to be 16, got %v", got)
	}
}

func TestPart2Example(t *testing.T) {
	content := `
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`
	got := part2(content)
	if got != 16 {
		t.Errorf("expected part2 to be 16, got %v", got)
	}
}
