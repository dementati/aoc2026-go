package shared

import (
	"flag"
	"fmt"
)

func ParseFlags() (int, int, string) {
	day := flag.Int("d", 1, "day")
	star := flag.Int("s", 1, "star")
	input := flag.String("i", "input.txt", "input file")
	flag.Parse()

	return *day, *star, fmt.Sprintf("day%d/%s", *day, *input)
}
