package day10

import (
	"strings"

	"github.com/dementati/aoc2026-go/shared"
)

type grid struct {
	p     shared.Set[shared.Vec]
	start shared.Vec
	goal  shared.Vec
}

func newGrid() grid {
	return grid{p: shared.Set[shared.Vec]{}}
}

func (g grid) neighbours(v shared.Vec) []shared.Vec {
	out := []shared.Vec{}

	if g.p.Has(v.Up()) {
		out = append(out, v.Up())
	}

	if g.p.Has(v.Down()) {
		out = append(out, v.Down())
	}

	if g.p.Has(v.Left()) {
		out = append(out, v.Left())
	}

	if g.p.Has(v.Right()) {
		out = append(out, v.Right())
	}

	return out
}

func (g grid) h(v shared.Vec) float64 {
	return v.Euclidean(g.goal)
}

func parseRegion(input string) region {
	w := strings.IndexRune(input, '\n')
	n := strings.Count(input, "@")
	gw := w / n

	out := region{}
	for range n {
		out = append(out, newGrid())
	}

	y := 0
	for line := range strings.SplitSeq(input, "\n") {
		x := 0
		for _, c := range line {
			i := x / gw
			cur := shared.Vec{X: x % gw, Y: y % gw}
			if c == '@' {
				out[i].p.Add(cur)
				out[i].start = cur
			} else if c == 'S' {
				out[i].p.Add(cur)
				out[i].goal = cur
			} else if c == '.' {
				out[i].p.Add(cur)
			}
			x++
		}
		y++
	}

	return out
}

func parse(input string) []region {
	out := []region{}
	for region := range strings.SplitSeq(input, "\n\n") {
		out = append(out, parseRegion(region))
	}
	return out
}

func cost[T comparable](x, y T) float64 {
	return 1.0
}

type region []grid

type state [16]shared.Vec

func (r region) get(f func(g grid) shared.Vec) state {
	out := state{}
	for i, g := range r {
		out[i] = f(g)
	}
	return out
}

func (r region) neighbours(s state) []state {
	getState := func(n func(shared.Vec) shared.Vec) state {
		out := state{}
		for i, g := range r {
			if g.p.Has(n(s[i])) {
				out[i] = n(s[i])
			} else {
				out[i] = s[i]
			}
		}
		return out
	}

	return []state{
		getState(func(v shared.Vec) shared.Vec { return v.Up() }),
		getState(func(v shared.Vec) shared.Vec { return v.Down() }),
		getState(func(v shared.Vec) shared.Vec { return v.Left() }),
		getState(func(v shared.Vec) shared.Vec { return v.Right() }),
	}
}

func (g grid) bfs() map[shared.Vec]int {
	out := map[shared.Vec]int{g.goal: 0}
	queue := []shared.Vec{g.goal}
	var cur shared.Vec
	for len(queue) > 0 {
		cur, queue = queue[0], queue[1:]

		for _, n := range g.neighbours(cur) {
			if _, ok := out[n]; !ok {
				out[n] = out[cur] + 1
				queue = append(queue, n)
			}
		}
	}

	return out
}

func (r region) bfs() []map[shared.Vec]int {
	out := []map[shared.Vec]int{}
	for _, g := range r {
		out = append(out, g.bfs())
	}
	return out
}

func Star1(input string) (any, error) {
	regions := parse(input)

	out := 1
	for _, region := range regions {
		sum := 0
		for _, g := range region {
			path, err := shared.FindPath(g.start, g.goal, g.h, g.neighbours, cost)
			if err != nil {
				return nil, err
			}

			sum += len(path) - 1

		}
		out *= sum
	}

	return out, nil
}

func Star2(input string) (any, error) {
	regions := parse(input)

	out := 1
	for _, r := range regions {
		bfs := r.bfs()

		h := func(s state) float64 {
			mpl := 0
			for i := range r {
				if bfs[i][s[i]] > mpl {
					mpl = bfs[i][s[i]]
				}
			}

			return float64(mpl)
		}

		start := r.get(func(g grid) shared.Vec { return g.start })
		goal := r.get(func(g grid) shared.Vec { return g.goal })
		path, err := shared.FindPath(start, goal, h, r.neighbours, cost)
		if err != nil {
			return nil, err
		}

		out *= len(path) - 1

	}

	return out, nil
}
