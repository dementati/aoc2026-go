package day3

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
)

type pos struct {
	x int
	y int
}

type posSet map[pos]struct{}

func setKey(s posSet) string {
	keys := slices.SortedFunc(maps.Keys(s), func(a, b pos) int {
		return cmp.Or(
			cmp.Compare(a.x, b.x),
			cmp.Compare(a.y, b.y),
		)
	})

	return fmt.Sprint(keys)
}

func parseMap(input string) posSet {
	x := 0
	y := 0
	out := posSet{}
	for _, c := range input {
		if c == '#' {
			out[pos{x, y}] = struct{}{}
		}

		if c == '\n' {
			y++
			x = 0
		} else {
			x++
		}
	}

	return out
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func findSquare(t1, t2 pos, trees posSet) string {

	// Skip vertical and horizontal aligned trees
	if t1.x == t2.x || t1.y == t2.y {
		return ""
	}

	// Skip non-squares
	if abs(t1.x-t2.x) != abs(t1.y-t2.y) {
		return ""
	}

	t3 := pos{t1.x, t2.y}
	t4 := pos{t2.x, t1.y}

	_, t3ok := trees[t3]
	if !t3ok {
		return ""
	}

	_, t4ok := trees[t4]
	if !t4ok {
		return ""
	}

	out := posSet{}
	out[t1] = struct{}{}
	out[t2] = struct{}{}
	out[t3] = struct{}{}
	out[t4] = struct{}{}

	return setKey(out)
}

func findRotSquare(t1, t2 pos, trees posSet) string {

	// Skip same
	if t1 == t2 {
		return ""
	}

	xoff := t2.x - t1.x
	yoff := t2.y - t1.y

	t3 := pos{t2.x - yoff, t2.y + xoff}
	t4 := pos{t3.x - xoff, t3.y - yoff}

	_, t3ok := trees[t3]
	if !t3ok {
		return ""
	}

	_, t4ok := trees[t4]
	if !t4ok {
		return ""
	}

	out := posSet{}
	out[t1] = struct{}{}
	out[t2] = struct{}{}
	out[t3] = struct{}{}
	out[t4] = struct{}{}

	return setKey(out)
}

func Star1(input string) (any, error) {
	trees := parseMap(input)

	squares := map[string]struct{}{}
	visited := map[pos]struct{}{}

	for t1 := range trees {
		visited[t1] = struct{}{}
		for t2 := range trees {
			_, ok := visited[t2]
			if ok {
				continue
			}

			sq := findSquare(t1, t2, trees)
			if sq != "" {
				squares[sq] = struct{}{}
			}
		}
	}

	return len(squares), nil
}

func Star2(input string) (any, error) {
	trees := parseMap(input)

	squares := map[string]struct{}{}
	visited := map[pos]struct{}{}

	for t1 := range trees {
		visited[t1] = struct{}{}
		for t2 := range trees {
			_, ok := visited[t2]
			if ok {
				continue
			}

			sq := findRotSquare(t1, t2, trees)
			if sq != "" {
				squares[sq] = struct{}{}
			}
		}
	}

	return len(squares), nil
}
