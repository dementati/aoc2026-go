package day1

import (
	"github.com/dementati/aoc2026-go/shared"
)

func Star1(input string) (any, error) {
	lines, err := shared.ReadFileAsIntegerLines(input)

	if err != nil {
		return nil, err
	}

	return len(lines), err
}

func Star2(input string) (any, error) {
	return nil, nil
}
