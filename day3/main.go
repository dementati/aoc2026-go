package day3

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/dementati/aoc2026-go/shared"
)

func setKey(s shared.Set[shared.Vec]) string {
	keys := slices.SortedFunc(maps.Keys(s), func(a, b shared.Vec) int {
		return cmp.Or(
			cmp.Compare(a.X, b.X),
			cmp.Compare(a.Y, b.Y),
		)
	})

	return fmt.Sprint(keys)
}

func squareKey(t1, t2, t3, t4 shared.Vec) string {
	return setKey(shared.Set[shared.Vec]{t1: {}, t2: {}, t3: {}, t4: {}})
}

func parseMap(input string) shared.Set[shared.Vec] {
	x := 0
	y := 0
	out := shared.Set[shared.Vec]{}
	for _, c := range input {
		if c == '#' {
			out.Add(shared.Vec{X: x, Y: y})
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

func findSquare(t1, t2 shared.Vec, trees shared.Set[shared.Vec]) (string, bool) {

	// Skip vertical and horizontal aligned trees
	if t1.X == t2.X || t1.Y == t2.Y {
		return "", false
	}

	// Skip non-squares
	if shared.Abs(t1.X-t2.X) != shared.Abs(t1.Y-t2.Y) {
		return "", false
	}

	t3 := shared.Vec{X: t1.X, Y: t2.Y}
	t4 := shared.Vec{X: t2.X, Y: t1.Y}

	if !trees.Has(t3) {
		return "", false
	}

	if !trees.Has(t4) {
		return "", false
	}

	return squareKey(t1, t2, t3, t4), true
}

func findRotSquare(t1, t2 shared.Vec, trees shared.Set[shared.Vec]) (string, bool) {
	if t1 == t2 {
		return "", false
	}

	off := t2.Sub(t1)

	t3 := shared.Vec{X: t2.X - off.Y, Y: t2.Y + off.X}
	if !trees.Has(t3) {
		return "", false
	}

	t4 := shared.Vec{X: t3.X - off.X, Y: t3.Y - off.Y}
	if !trees.Has(t4) {
		return "", false
	}

	return squareKey(t1, t2, t3, t4), true
}

func countSquares(input string, findSquare func(t1, t2 shared.Vec, trees shared.Set[shared.Vec]) (string, bool)) int {
	trees := parseMap(input)

	squares := shared.Set[string]{}
	visited := shared.Set[shared.Vec]{}

	for t1 := range trees {
		visited.Add(t1)
		for t2 := range trees {
			if visited.Has(t2) {
				continue
			}

			sq, ok := findSquare(t1, t2, trees)
			if ok {
				squares.Add(sq)
			}
		}
	}

	return len(squares)
}

func Star1(input string) (any, error) {
	return countSquares(input, findSquare), nil
}

func Star2(input string) (any, error) {
	return countSquares(input, findRotSquare), nil
}
