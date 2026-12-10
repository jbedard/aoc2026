package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/jbedard/aoc2026/lib"
)

//go:embed input.txt
var content string

type Op interface {
	Apply(int) int
}

type Append struct {
	Value int
}

func (a Append) Apply(x int) int {
	return x*10 + a.Value
}

type Multiply struct {
	Value int
}

func (m Multiply) Apply(x int) int {
	return x * m.Value
}

type Divide struct {
	Value int
}

func (d Divide) Apply(x int) int {
	return x / d.Value
}

type Replace struct {
	From int
	To   int
}

func (r Replace) Apply(x int) int {
	y, _ := strconv.Atoi(strings.ReplaceAll(fmt.Sprint(x), fmt.Sprint(r.From), fmt.Sprint(r.To)))
	return y
}

type Oct struct{}

func (o Oct) Apply(x int) int {
	y, _ := strconv.Atoi(strconv.FormatInt(int64(x), 8))
	return y
}

type Bksp struct{}

func (b Bksp) Apply(x int) int {
	return x / 10
}

func main() {
	fmt.Printf("Part1: %v\n", part1(content))
}

func parseOps(content string) []Op {
	ops := []Op{}
	for chunk := range lib.ReadChunks(content) {
		if chunk[0] != '[' || chunk[len(chunk)-1] != ']' {
			panic(fmt.Sprintf("Invalid operation: %v", chunk))
		}

		ops = append(ops, parseOp(chunk[1:len(chunk)-1]))
	}
	return ops
}

func parseOp(chunk string) Op {
	switch chunk {
	case "oct":
		return Oct{}
	case "bksp":
		return Bksp{}
	}

	switch chunk[0] {
	case '*':
		v, _ := strconv.Atoi(chunk[1:])
		return Multiply{Value: v}
	case '/':
		v, _ := strconv.Atoi(chunk[1:])
		return Divide{Value: v}
	}

	replIdx := strings.Index(chunk, "->")
	if replIdx != -1 {
		from, _ := strconv.Atoi(chunk[:replIdx])
		to, _ := strconv.Atoi(chunk[replIdx+2:])
		return Replace{From: from, To: to}
	}

	v, err := strconv.Atoi(chunk)
	if err != nil {
		panic(fmt.Sprintf("Invalid append value: %v", chunk))
	}
	return Append{Value: v}
}

func part1(content string) int {
	values := map[int]bool{}

	ops := parseOps(content)

	part1_recurse(values, ops, 0, 0)

	s := 0
	for v := range values {
		s += v
	}
	return s
}

func part1_recurse(values map[int]bool, ops []Op, current int, depth int) {
	values[current] = true

	if depth >= 3 {
		return
	}

	for _, op := range ops {
		part1_recurse(values, ops, op.Apply(current), depth+1)
	}
}
