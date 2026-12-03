package main

import (
	"fmt"
	"github.com/dementati/aoc2026-go/day1"
	"github.com/dementati/aoc2026-go/day2"
	"github.com/dementati/aoc2026-go/day3"
	"github.com/dementati/aoc2026-go/shared"
	"log"
	"time"
)

type Solver func(input string) (any, error)

var days = map[int][2]Solver{
	1: {day1.Star1, day1.Star2},
	2: {day2.Star1, day2.Star2},
	3: {day3.Star1, day3.Star2},
}

func main() {
	day, star, input := shared.ParseFlags()

	parts, ok := days[day]

	if !ok {
		log.Fatalf("day %d not implemented", day)
	}

	solve := parts[star-1]

	inputContent, err := shared.ReadFileAsStr(input)

	if err != nil {
		log.Fatalf("ERROR: couldn't read input file %v: %v", input, err)
	}

	start := time.Now()
	ans, err := solve(inputContent)
	if err != nil {
		log.Fatalf("ERROR! day %d star %d input: %s: %v", day, star, input, err)
	}
	fmt.Printf("day %d star %d input %s: %v (%s)\n", day, star, input, ans, time.Since(start))
}
