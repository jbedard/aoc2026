package main

import "testing"

func TestMatch(t *testing.T) {
	if !match("a?c", "abc") {
		t.Errorf("expected match for 'abc' and 'a?c'")
	}
	if !match("rgbrgbrgbr", "rgbrgbrgbr") {
		t.Errorf("expected match for 'rgbrgbrgbr' and 'rgbrgbrgbr'")
	}
	if !match("rgbrgbrgbr", "rgb") {
		t.Errorf("expected match for 'rgbrgbrgbr' and 'rgb'")
	}
	if !match("rgbrgbrgbr", "rgbrgbrgbr!!") {
		t.Errorf("expected match for 'rgbrgbrgbr' and 'rgbrgbrgbr'")
	}
	if match("a?d", "abc") {
		t.Errorf("expected no match for 'abc' and 'a?d'")
	}
	if match("abc", "a") {
		t.Errorf("expected no match for 'abc' and 'a'")
	}
	if !match("a?c", "arc") || !match("a?c", "abc") {
		t.Errorf("expected match for 'a?c' and 'arc' or 'abc'")
	}
	if !match("o??v???y", "ovyvo") {
		t.Errorf("expected match for 'o??v???y' and 'ovyvo'")
	}
	if !match("o??v???y", "ooyvo") {
		t.Errorf("expected match for 'o??v???y' and 'ooyvo'")
	}
}

func TestFindMatch(t *testing.T) {
	if findMatch("abc") != "abc" {
		t.Errorf("expected match for 'abc' and 'abc'")
	}
	if findMatch("abab") != "ab" {
		t.Errorf("expected match for 'abab' and 'ab'")
	}
	if got := findMatch("a?c"); got != "aoc" {
		t.Errorf("expected match for 'a?c' and 'aoc', got '%v'", got)
	}
	if got := findMatch("???"); got != "o" {
		t.Errorf("expected match for '???' and 'o', got '%v'", got)
	}
	if got := findMatch("a?a"); got != "a" {
		t.Errorf("expected match for 'a?a' and 'a', got '%v'", got)
	}
	if got := findMatch("rgbrgbrgbr"); got != "rgb" {
		t.Errorf("expected match for 'rgbrgbrgbr' and 'rgb', got '%v'", got)
	}
	if got := findMatch("?rv"); got != "vr" {
		t.Errorf("expected match for '?rv' and 'vr', got '%v'", got)
	}
	if got := findMatch("o??v???y"); got != "ooyvo" {
		t.Errorf("expected match for 'o??v???y' and 'ooyvo', got '%v'", got)
	}
	if got := findMatch("??bg?v??"); got != "ovbg" {
		t.Errorf("expected match for '??bg?v??' and 'ovbg', got '%v'", got)
	}
	if got := findMatch("??"); got != "o" {
		t.Errorf("expected match for '??' and 'o', got '%v'", got)
	}
	if got := findMatch("??b?????"); got != "b" {
		t.Errorf("expected match for '??b?????' and 'b', got '%v'", got)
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
