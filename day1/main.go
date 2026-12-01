package day1

import (
	"cmp"
	"maps"
	"slices"

	"github.com/dementati/aoc2026-go/shared"
)

func solve(input string, sortFunc func(int, int) int) (any, error) {
	ints, err := shared.ReadFileAsIntegerLines(input)

	if err != nil {
		return nil, err
	}

	var counts = map[int]int{}
	for _, x := range ints {
		counts[x]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return sortFunc(counts[a], counts[b])
	})

	out := 1
	for _, x := range keys[:3] {
		out *= x
	}

	return out, err
}

func Star1(input string) (any, error) {
	return solve(input, func(a, b int) int {
		return cmp.Compare(b, a)
	})
}

func Star2(input string) (any, error) {
	return solve(input, func(a, b int) int {
		return cmp.Compare(a, b)
	})
}
