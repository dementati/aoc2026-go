package main

import (
	"fmt"
	"github.com/dementati/aoc2026-go/day1"
	"github.com/dementati/aoc2026-go/day10"
	"github.com/dementati/aoc2026-go/day2"
	"github.com/dementati/aoc2026-go/day3"
	"github.com/dementati/aoc2026-go/day4"
	"github.com/dementati/aoc2026-go/day5"
	"github.com/dementati/aoc2026-go/day6"
	"github.com/dementati/aoc2026-go/day7"
	"github.com/dementati/aoc2026-go/day8"
	"github.com/dementati/aoc2026-go/day9"
	"github.com/dementati/aoc2026-go/shared"
	"log"
	"time"
)

type Solver func(input string) (any, error)

var days = map[int][2]Solver{
	1:  {day1.Star1, day1.Star2},
	2:  {day2.Star1, day2.Star2},
	3:  {day3.Star1, day3.Star2},
	4:  {day4.Star1, day4.Star2},
	5:  {day5.Star1, day5.Star2},
	6:  {day6.Star1, day6.Star2},
	7:  {day7.Star1, day7.Star2},
	8:  {day8.Star1, day8.Star2},
	9:  {day9.Star1, day9.Star2},
	10: {day10.Star1, day10.Star2},
}

func main() {
	day, star, inputContent := shared.ParseFlags()

	parts, ok := days[day]

	if !ok {
		log.Fatalf("day %d not implemented", day)
	}

	solve := parts[star-1]

	start := time.Now()
	ans, err := solve(inputContent)
	if err != nil {
		log.Fatalf("ERROR! day %d star %d input: %s: %v", day, star, inputContent, err)
	}
	fmt.Printf("day %d star %d: %v (%s)\n", day, star, ans, time.Since(start))
}
