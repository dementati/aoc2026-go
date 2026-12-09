package day9

import (
	"fmt"
	"strings"

	"github.com/dementati/aoc2026-go/shared"
)

var scores = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
	'.': 0,
}

type grid struct {
	g    map[shared.Vec]rune
	size shared.Vec
}

func (g grid) blocked(s shared.Vec, d shared.Vec) bool {
	// Destination out of bounds
	if d.X < 0 || d.Y < 0 || d.X >= g.size.X || d.Y >= g.size.Y {
		return true
	}

	// Destination obstacle
	if g.g[d] == '#' {
		return true
	}

	if s.Up() == d && (g.g[d] == 'L' || g.g[d] == 'J' || g.g[d] == '-') {
		return true
	}

	if s.Down() == d && (g.g[d] == 'F' || g.g[d] == '7' || g.g[d] == '-') {
		return true
	}

	if s.Left() == d && (g.g[d] == 'J' || g.g[d] == '7' || g.g[d] == '|') {
		return true
	}

	if s.Right() == d && (g.g[d] == 'L' || g.g[d] == 'F' || g.g[d] == '|') {
		return true
	}

	return false
}

func (g grid) connectRight(p shared.Vec) bool {
	return g.g[p] == 'F' || g.g[p] == '-' || g.g[p] == 'L'
}

func (g grid) connectLeft(p shared.Vec) bool {
	return g.g[p] == 'J' || g.g[p] == '-' || g.g[p] == '7'
}

func (g grid) connectUp(p shared.Vec) bool {
	return g.g[p] == 'J' || g.g[p] == '|' || g.g[p] == 'L'
}

func (g grid) connectDown(p shared.Vec) bool {
	return g.g[p] == 'F' || g.g[p] == '|' || g.g[p] == '7'
}

func (g grid) update() {
	updates := 1
	for updates > 0 {
		updates = 0

		for p, c := range g.g {
			if c != '.' {
				continue
			}

			if g.blocked(p, p.Left()) && g.blocked(p, p.Up()) {
				g.g[p] = 'F'
			} else if g.blocked(p, p.Left()) && g.blocked(p, p.Down()) {
				g.g[p] = 'L'
			} else if g.blocked(p, p.Right()) && g.blocked(p, p.Up()) {
				g.g[p] = '7'
			} else if g.blocked(p, p.Right()) && g.blocked(p, p.Down()) {
				g.g[p] = 'J'
			} else if g.blocked(p, p.Left()) && g.blocked(p, p.Right()) {
				g.g[p] = '|'
			} else if g.blocked(p, p.Up()) && g.blocked(p, p.Down()) {
				g.g[p] = '-'
			} else if g.connectRight(p.Left()) && g.connectLeft(p.Right()) {
				g.g[p] = '-'
			} else if g.connectUp(p.Down()) && g.connectDown(p.Up()) {
				g.g[p] = '|'
			} else if g.connectRight(p.Left()) && g.connectUp(p.Down()) {
				g.g[p] = '7'
			} else if g.connectLeft(p.Right()) && g.connectUp(p.Down()) {
				g.g[p] = 'F'
			} else if g.connectLeft(p.Right()) && g.connectDown(p.Up()) {
				g.g[p] = 'L'
			} else if g.connectRight(p.Left()) && g.connectDown(p.Up()) {
				g.g[p] = 'J'
			} else {
				continue
			}

			updates += 1
		}
		fmt.Printf("Updates: %v\n", updates)
		g.print()
	}
}

func (g grid) print() {
	fmt.Print("\n")
	for y := 0; y < g.size.Y; y++ {
		for x := 0; x < g.size.X; x++ {
			fmt.Printf("%c", g.g[shared.Vec{X: x, Y: y}])
		}

		fmt.Print("\n")
	}
}

func (g grid) score() int {
	out := 0
	for y := 0; y < g.size.Y; y++ {
		for x := 0; x < g.size.X; x++ {
			out += scores[g.g[shared.Vec{X: x, Y: y}]] * (1 + y + 1000*x)
		}
	}

	return out
}

func parse(input string) grid {
	g := map[shared.Vec]rune{}
	sz := shared.Zero
	cur := shared.Zero
	for line := range strings.SplitSeq(input, "\n") {
		for _, c := range line {
			g[cur] = c
			cur.X++

			if cur.X > sz.X {
				sz.X = cur.X
			}
		}
		cur.X = 0
		cur.Y++

		if cur.Y > sz.Y {
			sz.Y = cur.Y
		}
	}

	return grid{g: g, size: sz}
}

func Star1(input string) (any, error) {
	g := parse(input)
	g.print()
	g.update()
	return g.score(), nil
}

func Star2(input string) (any, error) {
	return nil, nil
}
