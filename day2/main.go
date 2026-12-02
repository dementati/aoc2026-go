package day2

import (
	"strings"

	"github.com/dementati/aoc2026-go/shared"
)

const pat = "roygbv"

func jump(cur, target int) int {
	if cur == target {
		return len(pat)
	} else {
		return shared.Mod((target - cur), len(pat))
	}
}

func Star1(input string) (any, error) {
	dist := 0
	for _, c := range input {
		cur := dist % len(pat)
		target := strings.IndexRune(pat, c)
		dist += jump(cur, target)
	}

	return dist, nil
}

func Star2(input string) (any, error) {
	moves := map[int]int{}
	for _, c := range input {
		moves[strings.IndexRune(pat, c)] += 1
	}

	dist := 0
	for range len(input) {
		cur := dist % len(pat)
		for i := range len(pat) {
			move := shared.Mod(cur-i, len(pat))
			if moves[move] > 0 {
				moves[move]--
				dist += jump(cur, move)
				break
			}
		}
	}

	return dist, nil
}
