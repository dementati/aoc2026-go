package day6

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/dementati/aoc2026-go/shared"
)

// coordMap
type coordMap map[shared.Vec]string

func (cm coordMap) in(p shared.Vec) bool {
	_, ok := cm[p]
	return ok
}

func (cm coordMap) dim() shared.Vec {
	mx := 0
	my := 0
	for v := range cm {
		if v.X > mx {
			mx = v.X
		}

		if v.Y > my {
			my = v.Y
		}
	}

	return shared.Vec{X: mx + 1, Y: my + 1}
}

// idSet
type idSet map[string]struct{}

func (i idSet) add(id string) {
	i[id] = struct{}{}
}

func (i idSet) in(id string) bool {
	_, ok := i[id]
	return ok
}

func (i idSet) contains(o idSet) bool {
	for id := range o {
		if !i.in(id) {
			return false
		}
	}

	return true
}

func (i idSet) disjoint(o idSet) bool {
	for id := range o {
		if i.in(id) {
			return false
		}
	}

	return true
}

func (i idSet) diff(o idSet) idSet {
	out := idSet{}
	for id := range i {
		if !o.in(id) {
			out.add(id)
		}
	}

	return out
}

// neighbours
type neighbours map[string]idSet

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

func (n neighbours) add(id string, nn string) {
	_, ok := n[id]
	if !ok {
		n[id] = idSet{}
	}

	n[id].add(nn)
}

func (n neighbours) corner() string {
	for k, v := range n {
		if len(v) == 2 {
			return k
		}
	}

	return ""
}

func (n neighbours) query(nn idSet, ex idSet) string {
	for k, v := range n {
		if !ex.in(k) && v.contains(nn) && v.disjoint(ex) {
			return k
		}
	}

	return ""
}

func build(n neighbours) coordMap {
	c := n.corner()
	v := idSet{}

	coords := coordMap{}
	coords[shared.Vec{X: 0, Y: 0}] = c
	v.add(c)

	cn := slices.Collect(maps.Keys(n[c]))
	coords[shared.Vec{X: 0, Y: 1}] = cn[0]
	coords[shared.Vec{X: 1, Y: 0}] = cn[1]
	v.add(cn[0])
	v.add(cn[1])

	queue := []shared.Vec{{X: 0, Y: 2}, {X: 1, Y: 1}, {X: 2, Y: 0}}
	var cur shared.Vec
	for len(queue) > 0 {
		cur, queue = queue[0], queue[1:]

		// Find all known neighbours
		curN := idSet{}
		if cur.X-1 >= 0 {
			curN.add(coords[shared.Vec{X: cur.X - 1, Y: cur.Y}])
		}

		if cur.Y-1 >= 0 {
			curN.add(coords[shared.Vec{X: cur.X, Y: cur.Y - 1}])
		}

		id := n.query(curN, v.diff(curN))

		if id != "" {
			coords[cur] = id
			v.add(id)

			n1 := shared.Vec{X: cur.X + 1, Y: cur.Y}
			if !coords.in(n1) {
				queue = append(queue, n1)
			}

			n2 := shared.Vec{X: cur.X, Y: cur.Y + 1}
			if !coords.in(n2) {
				queue = append(queue, n2)
			}
		}

	}

	return coords
}

func Star1(input string) (any, error) {
	n := parse(input)
	coords := build(n)
	return coords[coords.dim().Sdiv(2)], nil
}

func Star2(input string) (any, error) {
	n := parse(input)
	coords2id := build(n)

	id2coords := map[string]shared.Vec{}
	for k, v := range coords2id {
		id2coords[v] = k
	}

	d := id2coords["2"].Sub(id2coords["1"])
	d = d.Div(d.Abs())
	off := shared.Vec{X: 47 - 27, Y: 30 - 4}

	fmt.Printf("%v\n", d)
	fmt.Printf("%v\n", id2coords["2"].Sub(id2coords["1"]))
	fmt.Printf("%v\n", id2coords["1"])

	target := id2coords["2026"].Add(off)

	return fmt.Sprintf("%v,%v", target.X, target.Y), nil
}
