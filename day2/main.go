package day2

import (
	"strings"

	"github.com/dementati/aoc2026-go/shared"
)

func Star1(input string) (any, error) {
	program, err := shared.ReadFileAsStr(input)

	if err != nil {
		return nil, err
	}

	dist := 0
	pat := "roygbv"
	for _, c := range program {
		cur := dist % len(pat)
		target := strings.IndexRune(pat, c)
		jmp := len(pat)
		if cur != target {
			jmp = shared.Mod((target - cur), len(pat))
		}
		dist += jmp
	}

	return dist, err
}

func Star2(input string) (any, error) {
	return nil, nil
}
