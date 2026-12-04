package shared

import (
	"flag"
	"fmt"
	"log"
)

func ParseFlags() (int, int, string) {
	day := flag.Int("d", 1, "day")
	star := flag.Int("s", 1, "star")
	inputFile := flag.String("f", "", "input file")
	input := flag.String("i", "", "input")
	flag.Parse()

	if *inputFile != "" {
		path := fmt.Sprintf("day%d/%s", *day, *inputFile)
		content, err := ReadFileAsStr(path)

		if err != nil {
			log.Fatalf("ERROR: couldn't read input file %v: %v", input, err)
		}

		return *day, *star, content
	}

	if *input != "" {
		return *day, *star, *input
	}

	panic("ERROR: must provide either input or input file")
}
