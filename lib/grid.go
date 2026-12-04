package lib

import "strings"

type Grid struct {
	rows []string
}

func NewGrid(content string) *Grid {
	rows := strings.Split(strings.TrimSpace(content), "\n")

	return &Grid{
		rows: rows,
	}
}

func (g *Grid) At(r, c int) rune {
	if r < 0 || r >= g.Height() || c < 0 || c >= g.Width() {
		panic("index out of bounds")
	}
	return rune(g.rows[r][c])
}

func (g *Grid) Width() int {
	if len(g.rows) == 0 {
		return 0
	}
	return len(g.rows[0])
}

func (g *Grid) Height() int {
	return len(g.rows)
}
