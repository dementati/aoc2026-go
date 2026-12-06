package day6

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dementati/aoc2026-go/shared"
)

type grid map[shared.Vec]string

func (g grid) has(p shared.Vec) bool {
	_, ok := g[p]
	return ok
}

func (g grid) size() shared.Vec {
	mx := 0
	my := 0
	for pos := range g {
		if pos.X > mx {
			mx = pos.X
		}

		if pos.Y > my {
			my = pos.Y
		}
	}

	return shared.Vec{X: mx + 1, Y: my + 1}
}

type neighbours map[string]shared.Set[string]

func parse(input string) neighbours {
	n := neighbours{}

	for _, line := range strings.Split(input, "\n") {
		parts := strings.Split(line, "-")
		id := parts[0]
		others := strings.Split(parts[1], ",")

		for _, o := range others {
			n.add(id, o)
			n.add(o, id)
		}
	}

	return n
}

func (n neighbours) add(id, nn string) {
	if n[id] == nil {
		n[id] = shared.Set[string]{}
	}

	n[id].Add(nn)
}

func (n neighbours) corner() (string, bool) {
	for _, k := range slices.Sorted(maps.Keys(n)) {
		if len(n[k]) == 2 {
			return k, true
		}
	}

	return "", false
}

func (n neighbours) query(inc, exc shared.Set[string]) (string, bool) {
	for id, idn := range n {
		if !exc.Has(id) && idn.Contains(inc) && idn.Disjoint(exc) {
			return id, true
		}
	}

	return "", false
}

func buildGrid(n neighbours) grid {
	c, _ := n.corner()
	v := shared.Set[string]{}

	g := grid{}
	g[shared.Zero] = c
	v.Add(c)

	cn := slices.Sorted(maps.Keys(n[c]))
	g[shared.Down] = cn[0]
	g[shared.Right] = cn[1]
	v.Add(cn[0])
	v.Add(cn[1])

	queue := []shared.Vec{{X: 0, Y: 2}, {X: 1, Y: 1}, {X: 2, Y: 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		curN := shared.Set[string]{}
		if cur.X-1 >= 0 {
			curN.Add(g[cur.Add(shared.Left)])
		}

		if cur.Y-1 >= 0 {
			curN.Add(g[cur.Add(shared.Up)])
		}

		id, ok := n.query(curN, v.Diff(curN))

		if ok {
			g[cur] = id
			v.Add(id)

			n1 := cur.Add(shared.Right)
			if !g.has(n1) {
				queue = append(queue, n1)
			}

			n2 := cur.Add(shared.Down)
			if !g.has(n2) {
				queue = append(queue, n2)
			}
		}

	}

	return g
}

func convert(v shared.Vec) shared.Vec {
	return shared.Vec{X: -v.Y, Y: v.X}
}

func Star1(input string) (any, error) {
	n := parse(input)
	g := buildGrid(n)
	return g[g.size().Sdiv(2)], nil
}

func Star2(input string) (any, error) {
	n := parse(input)
	g := buildGrid(n)

	positions := map[string]shared.Vec{}
	for pos, id := range g {
		positions[id] = pos
	}

	t1 := shared.Vec{X: 47, Y: 30}
	c1 := convert(positions["1"])
	off := t1.Sub(c1)
	target := convert(positions["2026"]).Add(off)

	return fmt.Sprintf("%v,%v", target.X, target.Y), nil
}
