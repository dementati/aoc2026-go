package day9

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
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
	u    shared.UnionFind[shared.Vec]
}

func (g grid) set(p shared.Vec, c rune) bool {
	el := g.earlyLoop(p, c)

	if g.connectDown(p.Up()) && (c == '|' || c == 'L' || c == 'J') {
		g.u.Union(p, p.Up())
	}

	if g.connectUp(p.Down()) && (c == '|' || c == 'F' || c == '7') {
		g.u.Union(p, p.Down())
	}

	if g.connectLeft(p.Right()) && (c == '-' || c == 'F' || c == 'L') {
		g.u.Union(p, p.Right())
	}

	if g.connectRight(p.Left()) && (c == '-' || c == '7' || c == 'J') {
		g.u.Union(p, p.Left())
	}

	g.g[p] = c

	return el
}

func (g grid) clone() grid {
	return grid{
		g:    maps.Clone(g.g),
		size: g.size,
		u:    maps.Clone(g.u),
	}
}

func (g grid) earlyLoop(p shared.Vec, c rune) bool {
	var p1, p2 shared.Vec
	switch c {
	case '|':
		p1 = p.Up()
		p2 = p.Down()
	case '-':
		p1 = p.Left()
		p2 = p.Right()
	case 'F':
		p1 = p.Right()
		p2 = p.Down()
	case '7':
		p1 = p.Left()
		p2 = p.Down()
	case 'L':
		p1 = p.Right()
		p2 = p.Up()
	case 'J':
		p1 = p.Left()
		p2 = p.Up()
	}

	x := g.u.Find(p1) == g.u.Find(p2) && g.open() > 1

	if x {
		fmt.Printf("EL: %v\n", x)
	}
	return x
}

func (g grid) placements() map[shared.Vec][]rune {
	runes := shared.Set[rune]{}
	for k := range scores {
		if k == '.' {
			continue
		}

		runes.Add(k)
	}

	out := map[shared.Vec][]rune{}
	for p, c := range g.g {

		if c == '.' {
			legal := runes.Clone()

			if g.blocked(p, p.Up()) || g.blocked(p, p.Down()) || g.connectRight(p.Left()) || g.connectLeft(p.Right()) {
				legal.Remove('|')
			}

			if g.blocked(p, p.Left()) || g.blocked(p, p.Right()) || g.connectUp(p.Down()) || g.connectDown(p.Up()) {
				legal.Remove('-')
			}

			if g.blocked(p, p.Down()) || g.blocked(p, p.Right()) || g.connectDown(p.Up()) || g.connectRight(p.Left()) {
				legal.Remove('F')
			}

			if g.blocked(p, p.Down()) || g.blocked(p, p.Left()) || g.connectDown(p.Up()) || g.connectLeft(p.Right()) {
				legal.Remove('7')
			}

			if g.blocked(p, p.Up()) || g.blocked(p, p.Right()) || g.connectUp(p.Down()) || g.connectRight(p.Left()) {
				legal.Remove('L')
			}

			if g.blocked(p, p.Up()) || g.blocked(p, p.Left()) || g.connectUp(p.Down()) || g.connectLeft(p.Right()) {
				legal.Remove('J')
			}

			for c := range legal {
				out[p] = append(out[p], c)
			}
		}
	}

	return out
}

func (g grid) blocked(s shared.Vec, d shared.Vec) bool {
	// Destination out of bounds
	if d.X < 0 || d.Y < 0 || d.X >= g.size.X || d.Y >= g.size.Y {
		return true
	}

	if g.g[s] == '#' || g.g[d] == '#' {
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

func (g grid) connected(a shared.Vec, b shared.Vec) bool {
	if a.Manhattan(b) != 1 {
		return false
	}

	if g.blocked(a, b) {
		return false
	}

	if a.Up() == b && g.connectUp(a) || g.connectDown(b) {
		return true
	}

	if a.Down() == b && g.connectDown(a) || g.connectUp(b) {
		return true
	}

	if a.Left() == b && g.connectLeft(a) || g.connectRight(b) {
		return true
	}

	if a.Right() == b && g.connectRight(a) || g.connectLeft(b) {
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

func (g grid) open() int {
	out := 0
	for _, c := range g.g {
		if c == '.' {
			out++
		}
	}

	return out
}

func (g grid) unblocked() int {
	out := 0
	for _, c := range g.g {
		if c != '#' {
			out++
		}
	}

	return out
}

func (g grid) loops() int {
	return len(g.u.Groups())
}

func (g grid) update() bool {
	updates := 1
	for updates > 0 {
		updates = 0

		for p, c := range g.g {
			if c != '.' {
				continue
			}

			var el bool
			if g.blocked(p, p.Left()) && g.blocked(p, p.Up()) {
				el = g.set(p, 'F')
			} else if g.blocked(p, p.Left()) && g.blocked(p, p.Down()) {
				el = g.set(p, 'L')
			} else if g.blocked(p, p.Right()) && g.blocked(p, p.Up()) {
				el = g.set(p, '7')
			} else if g.blocked(p, p.Right()) && g.blocked(p, p.Down()) {
				el = g.set(p, 'J')
			} else if g.blocked(p, p.Left()) && g.blocked(p, p.Right()) {
				el = g.set(p, '|')
			} else if g.blocked(p, p.Up()) && g.blocked(p, p.Down()) {
				el = g.set(p, '-')
			} else if g.connectRight(p.Left()) && g.connectLeft(p.Right()) {
				el = g.set(p, '-')
			} else if g.connectUp(p.Down()) && g.connectDown(p.Up()) {
				el = g.set(p, '|')
			} else if g.connectRight(p.Left()) && g.connectUp(p.Down()) {
				el = g.set(p, '7')
			} else if g.connectLeft(p.Right()) && g.connectUp(p.Down()) {
				el = g.set(p, 'F')
			} else if g.connectLeft(p.Right()) && g.connectDown(p.Up()) {
				el = g.set(p, 'L')
			} else if g.connectRight(p.Left()) && g.connectDown(p.Up()) {
				el = g.set(p, 'J')
			} else {
				continue
			}

			if el {
				return true
			}

			updates += 1
		}
	}

	return false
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

var glyphs = map[rune]rune{
	'|': '│',
	'-': '─',
	'F': '┌',
	'7': '┐',
	'L': '└',
	'J': '┘',
	'.': '·',
	'#': '█',
}

// prettyPrint is print with box-drawing glyphs instead of the ASCII stand-ins.
func (g grid) prettyPrint() {
	var sb strings.Builder
	sb.WriteByte('\n')
	for y := 0; y < g.size.Y; y++ {
		for x := 0; x < g.size.X; x++ {
			c := g.g[shared.Vec{X: x, Y: y}]
			if gl, ok := glyphs[c]; ok {
				c = gl
			}
			sb.WriteRune(c)
		}
		sb.WriteByte('\n')
	}
	fmt.Print(sb.String())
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

	return grid{g: g, size: sz, u: shared.UnionFind[shared.Vec]{}}
}

func Star1(input string) (any, error) {
	g := parse(input)
	g.print()
	g.update()
	return g.score(), nil
}

func test(g grid) (int, bool) {
	// Enumerate every legal placement in every open position
	placements := g.placements()

	// If no legal placements for some open position, the grid is dead
	if len(placements) == 0 || len(placements) < g.open() {
		return 0, false
	}

	// Fewest positions first
	positions := slices.SortedFunc(maps.Keys(placements), func(p1, p2 shared.Vec) int {
		return cmp.Compare(len(placements[p1]), len(placements[p2]))
	})

	p := positions[0]

	for _, c := range placements[p] {
		// - Set placement
		gc := g.clone()
		gc.set(p, c)

		// - Run update
		if gc.update() {
			continue
		}

		// - If no open spots, return answer
		if gc.open() == 0 && gc.loops() == 1 {
			gc.prettyPrint()
			return gc.score(), true
		}

		// - If open spots, call test on clone of grid
		score, ok := test(gc)
		if ok {
			return score, true
		}
	}

	return 0, false
}

type edge struct {
	a shared.Vec
	b shared.Vec
}

func (e edge) neighbours() shared.Set[edge] {
	out := shared.Set[edge]{}

	out.Add(newEdge(e.a, e.a.Up()))
	out.Add(newEdge(e.a, e.a.Down()))
	out.Add(newEdge(e.a, e.a.Left()))
	out.Add(newEdge(e.a, e.a.Right()))
	out.Add(newEdge(e.b, e.b.Up()))
	out.Add(newEdge(e.b, e.b.Down()))
	out.Add(newEdge(e.b, e.b.Left()))
	out.Add(newEdge(e.b, e.b.Right()))
	out.Remove(e)

	return out
}

func newEdge(p, q shared.Vec) edge {
	if q.Y < p.Y || (q.Y == p.Y && q.X < p.X) {
		p, q = q, p
	}
	return edge{a: p, b: q}
}

type edges map[edge]bool

func (es edges) open(e edge) bool {
	if open, ok := es[e]; ok {
		return open
	}

	return false
}

func (es edges) closed(e edge) bool {
	if open, ok := es[e]; ok {
		return !open
	}

	return false
}

func neighbours(v shared.Vec) []edge {
	return []edge{
		newEdge(v, v.Up()),
		newEdge(v, v.Down()),
		newEdge(v, v.Left()),
		newEdge(v, v.Right()),
	}
}

func (g grid) update2() {
	es := edges{}

	u := shared.UnionFind[edge]{}

	for g.open() > 0 {
		for p1 := range g.g {
			for p2 := range g.g {
				if p1.Manhattan(p2) != 1 {
					continue
				}

				e := newEdge(p1, p2)

				if _, ok := es[e]; ok {
					continue
				}

				if g.connected(p1, p2) {
					es[e] = true

					for n := range e.neighbours() {
						if es.open(n) {
							u.Union(e, n)
						}
					}

					continue
				}

				if g.blocked(p1, p2) {
					es[e] = false
					continue
				}

				// If forms premature loop, set false
				a := shared.Set[edge]{}
				for _, n := range neighbours(p1) {
					if es.open(n) {
						a.Add(u.Find(n))
					}
				}

				b := shared.Set[edge]{}
				for _, n := range neighbours(p2) {
					if es.open(n) {
						b.Add(u.Find(n))
					}
				}

				group := a.First()
				if len(a) == 1 && group == b.First() && len(u.Groups()[group]) != g.unblocked()-1 {
					es[e] = false
				}
			}
		}

		for p, c := range g.g {
			if c != '.' {
				continue
			}

			u := newEdge(p, p.Up())
			d := newEdge(p, p.Down())
			l := newEdge(p, p.Left())
			r := newEdge(p, p.Right())
			ou := es.open(u)
			od := es.open(d)
			ol := es.open(l)
			or := es.open(r)
			cu := es.closed(u) || p.Up().Y < 0
			cd := es.closed(d) || p.Down().Y >= g.size.Y
			cl := es.closed(l) || p.Left().X < 0
			cr := es.closed(r) || p.Right().X >= g.size.X

			if ou && od {
				g.set(p, '|')
			} else if ol && or {
				g.set(p, '-')
			} else if ou && or {
				g.set(p, 'L')
			} else if od && or {
				g.set(p, 'F')
			} else if ou && ol {
				g.set(p, 'J')
			} else if od && ol {
				g.set(p, '7')
			} else if cu && cd {
				g.set(p, '-')
			} else if cl && cr {
				g.set(p, '|')
			} else if cu && cr {
				g.set(p, '7')
			} else if cd && cr {
				g.set(p, 'J')
			} else if cu && cl {
				g.set(p, 'F')
			} else if cd && cl {
				g.set(p, 'L')
			}
		}

		g.prettyPrint()
	}
}

func Star2(input string) (any, error) {
	g := parse(input)
	fmt.Printf("%v\n", g.size)
	g.update2()
	g.prettyPrint()
	return g.score(), nil
}
